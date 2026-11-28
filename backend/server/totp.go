package server

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"image/png"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"go_pakito/models"
)

const (
	totpIssuer   = "Pak170" // name that will be shown in the app
	totpPeriod   = 30
	mfaCookie    = "mfa"
	mfaTTL       = 5 * time.Minute
	mfaMaxTries  = 5
)

// ---------------------------------------------------------------- encryption of the secret

var (
	totpKeyOnce sync.Once
	totpKeyVal  []byte
	totpKeyErr  error
)

func totpKey() ([]byte, error) {
	totpKeyOnce.Do(func() {
		k, err := hex.DecodeString(os.Getenv("TOTP_ENC_KEY"))
		if err != nil || len(k) != 32 {
			totpKeyErr = errors.New("TOTP_ENC_KEY must be 64 hexadecimal characters (32 bytes)")
			return
		}
		totpKeyVal = k
	})
	return totpKeyVal, totpKeyErr
}

// CheckTOTPConfig is used to abort the boot process if the key is missing.
func CheckTOTPConfig() error {
	_, err := totpKey()
	return err
}

func encryptSecret(plain string) (string, error) {
	key, err := totpKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	// nonce || ciphertext, in base64
	out := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

func decryptSecret(enc string) (string, error) {
	key, err := totpKey()
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("secreto corrupto")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// ---------------------------------------------------------------- verification

func validCodeFormat(code string) bool {
	if len(code) != 6 {
		return false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// verifyTOTP checks the code against the previous, current, and next intervals.
// Returns the interval number (unix/30) that matched.
// It always checks all three so that the response time does not depend on which one matches.
func verifyTOTP(secret, code string, now time.Time) (int64, bool) {
	opts := totp.ValidateOpts{
		Period:    totpPeriod,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
	}
	found := int64(-1)
	for _, off := range []int{-1, 0, 1} {
		t := now.Add(time.Duration(off*totpPeriod) * time.Second)
		want, err := totp.GenerateCodeCustom(secret, t, opts)
		if err != nil {
			return 0, false
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			found = t.Unix() / totpPeriod
		}
	}
	return found, found >= 0
}

// consumeStep marks the interval as used. It fails if that interval (or a later one)
// has already been used: this ensures that the same code cannot be used twice (anti-replay).
// The conditional UPDATE is atomic, so two simultaneous requests cannot both succeed.
func consumeStep(db *gorm.DB, userID uint, step int64) bool {
	res := db.Model(&models.User{}).
		Where("id = ? AND (totp_last_step IS NULL OR totp_last_step < ?)", userID, step).
		Update("totp_last_step", step)
	return res.Error == nil && res.RowsAffected == 1
}

// checkUserCode decrypts the user's secret and validates and redeems the code.
func checkUserCode(db *gorm.DB, u *models.User, code string) bool {
	if u.TOTPSecret == nil || !validCodeFormat(code) {
		return false
	}
	secret, err := decryptSecret(*u.TOTPSecret)
	if err != nil {
		return false
	}
	step, ok := verifyTOTP(secret, code, time.Now())
	return ok && consumeStep(db, u.ID, step)
}

type totpBody struct {
	Code     string `json:"code" form:"code"`
	Password string `json:"password" form:"password"`
}

// ---------------------------------------------------------------- activate / deactivate

func TOTPSetup(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var u models.User
		if err := db.First(&u, UserID(c)).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		if u.TOTPEnabled {
			c.JSON(http.StatusConflict, gin.H{"error": "2FA already activated"})
			return
		}

		key, err := totp.Generate(totp.GenerateOpts{
			Issuer:      totpIssuer,
			AccountName: u.Username,
			Period:      totpPeriod,
			Digits:      otp.DigitsSix,
			Algorithm:   otp.AlgorithmSHA1,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		enc, err := encryptSecret(key.Secret())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		// It is now saved, but remains disabled until /enable confirms a code.
        // Calling /setup again replaces the pending secret.
		err = db.Model(&models.User{}).Where("id = ?", u.ID).
			Updates(map[string]any{"totp_secret": enc, "totp_last_step": nil}).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}

		img, err := key.Image(220, 220)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}

		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{
			"secret":      key.Secret(), // to enter it manually in the app
			"otpauth_url": key.URL(),
			"qr_png":      "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()),
		})
	}
}

func TOTPEnable(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var b totpBody
		if err := c.ShouldBind(&b); err != nil || !validCodeFormat(b.Code) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "The code must be 6 digits long"})
			return
		}
		var u models.User
		if err := db.First(&u, UserID(c)).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		if u.TOTPEnabled {
			c.JSON(http.StatusConflict, gin.H{"error": "2FA already activated"})
			return
		}
		if u.TOTPSecret == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "There is no 2FA activation in progress"})
			return
		}
		if !checkUserCode(db, &u, b.Code) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid code"})
			return
		}
		if err := db.Model(&models.User{}).Where("id = ?", u.ID).Update("totp_enabled", true).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"totp_enabled": true})
	}
}

func TOTPDisable(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var b totpBody
		if err := c.ShouldBind(&b); err != nil || !validCodeFormat(b.Code) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "The password or 6-digit code is missing"})
			return
		}
		var u models.User
		if err := db.First(&u, UserID(c)).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		if !u.TOTPEnabled {
			c.JSON(http.StatusBadRequest, gin.H{"error": "2FA is not activated"})
			return
		}
		// Requires both: password and code
		if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(b.Password)) != nil ||
			!checkUserCode(db, &u, b.Code) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "password or code incorrect"})
			return
		}
		err := db.Model(&models.User{}).Where("id = ?", u.ID).Updates(map[string]any{
			"totp_enabled":   false,
			"totp_secret":    nil,
			"totp_last_step": nil,
		}).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// ---------------------------------------------------------------- Step 2 of the login process

type mfaChallenge struct {
	userID   uint
	expires  time.Time
	attempts int
}

var (
	mfaMu         sync.Mutex
	mfaChallenges = map[uint64]*mfaChallenge{}
)

// startMFAChallenge is called from Login when the password is correct and 2FA is enabled.
// It is a short-lived state (5 min) in memory: if the backend restarts, the user
// simply has to re-enter the password.
func startMFAChallenge(c *gin.Context, userID uint) error {
	token, err := newToken()
	if err != nil {
		return err
	}

	mfaMu.Lock()
	now := time.Now()
	for k, v := range mfaChallenges { // Deleting expired items
		if now.After(v.expires) {
			delete(mfaChallenges, k)
		}
	}
	mfaChallenges[token] = &mfaChallenge{userID: userID, expires: now.Add(mfaTTL)}
	mfaMu.Unlock()

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     mfaCookie,
		Value:    tokenString(token),
		Path:     "/api/login/2fa", // It is only sent to this endpoint
		MaxAge:   int(mfaTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func clearMFACookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: mfaCookie, Value: "", Path: "/api/login/2fa", MaxAge: -1, HttpOnly: true,
	})
}

func LoginTOTP(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var b totpBody
		if err := c.ShouldBind(&b); err != nil || !validCodeFormat(b.Code) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "The code must be 6 digits long"})
			return
		}

		cookie, err := c.Cookie(mfaCookie)
		token, ok := parseToken(cookie)
		if err != nil || !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "First, enter your username and password."})
			return
		}

		// Count the attempts BEFORE verifying, so that it cannot be guessed an unlimited number of times
		mfaMu.Lock()
		ch, exists := mfaChallenges[token]
		if !exists || time.Now().After(ch.expires) {
			delete(mfaChallenges, token)
			mfaMu.Unlock()
			clearMFACookie(c)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Verification has expired. Please log in again."})
			return
		}
		ch.attempts++
		if ch.attempts > mfaMaxTries {
			delete(mfaChallenges, token)
			mfaMu.Unlock()
			clearMFACookie(c)
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many attempts—please log in again"})
			return
		}
		userID := ch.userID
		mfaMu.Unlock()

		var user models.User
		if err := db.First(&user, userID).Error; err != nil || !user.TOTPEnabled {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid code"})
			return
		}
		if !checkUserCode(db, &user, b.Code) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid code"})
			return
		}

		// Correct: The challenge is completed, and the actual session is created.
		mfaMu.Lock()
		delete(mfaChallenges, token)
		mfaMu.Unlock()
		clearMFACookie(c)

		if err := startSession(c, db, user.ID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		c.JSON(http.StatusOK, user)
	}
}