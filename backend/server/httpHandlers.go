package server

import (
	"context"
	"fmt"
	"go_pakito/Notification"
	"go_pakito/Session"
	"go_pakito/dbp"
	"go_pakito/models"
	"go_pakito/validation"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// - GET ----------------------------------------------------------------------

/* When a logged-in user opens the app, this sends all existing users info */
func (h *Hub) getUsers(c *gin.Context) {
	users, err := dbp.SelectAny[models.User](c.Request.Context(), h.DB)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError,
			gin.H{"error": "error interno del servidor"})
		return
	}
	c.JSON(http.StatusOK, users)
}

/* When a logged-in user opens the app, this sends all their existing chats */
func (h *Hub) getChats(c *gin.Context) {
	userID, exists := c.Get("userID")
	if exists != true {
		c.AbortWithStatusJSON(http.StatusInternalServerError,
			gin.H{"error": "error interno del servidor"})
		return
	}

	chats, _, err := dbp.SelectAllChatsOfUser(c.Request.Context(), h.DB, userID.(uint))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError,
			gin.H{"error": "error interno del servidor"})
		return
	}
	//log.Printf("GETCHATS:::: %v\n\n\n\n",chats)
	c.JSON(http.StatusOK, chats)
}

func (h *Hub) getNotifications(c *gin.Context) {
	notifications, err := dbp.SelectAnyWhere[models.Notification](c.Request.Context(),
		h.DB, "user_id = ?", UserID(c))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError,
			gin.H{"error": "error interno del servidor"})
		return
	}
	c.JSON(http.StatusOK, notifications)
}

func getUserSlice(c *gin.Context, h *Hub, userIDS []uint) ([]models.User, error) {

	var users []models.User = make([]models.User, 0)
	var err error

	for _, userID := range  userIDS {
		user, err := dbp.SelectAnyByID[models.User](c.Request.Context(), h.DB, userID)
		if err != nil{
			c.AbortWithStatusJSON(http.StatusInternalServerError,
				gin.H{"error": "error interno de servidor"})
			log.Printf("error finding chat in DB -> %v\n", err)
			return []models.User{}, err
		}
		users = append(users, user)
	}
	return users, err
}

// - POST----------------------------------------------------------------------

func postChatDB(c *gin.Context, h *Hub, chat *models.CreateChatData, s session.Session) (models.Chat, error){
	// Chat creation and insertion into DB
	tx := h.DB.Begin()
	if tx.Error != nil {
		return models.Chat{}, tx.Error
	}
	var privateChatUsers *string = nil

	if chat.Name == "" { // Create private_chat_users to avoid duplicated private chats
		user1 := min(chat.UserIDs[0], s.GetID())
		user2 := max(chat.UserIDs[0], s.GetID())
		privateChatUsers = new(fmt.Sprintf("%v_%v\n", user1, user2))
	}
	chatDB := models.NewChat(chat.Name, s.GetID(), privateChatUsers)
	err := dbp.InsertAny(c.Request.Context(), h.DB, &chatDB)
	if err != nil {
		tx.Rollback()
		return models.Chat{}, err
	}

	// Insertion of the users
	err = dbp.InsertUsersInChat(c.Request.Context(), tx, chatDB.ID, append(chat.UserIDs, s.GetID()))
	if err != nil {
		tx.Rollback()
		return models.Chat{}, err
	}

	// Select chat by id.
	chatDB, err = dbp.SelectAnyByID[models.Chat](c.Request.Context(), tx, chatDB.ID)
	if err != nil {
		tx.Rollback()
		return models.Chat{}, err
	}

	return chatDB, tx.Commit().Error
}

func (h *Hub) postChats(c *gin.Context) {

	var chat models.CreateChatData

	// - Validating request input -
	var err error = c.BindJSON(&chat)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "JSON no válido"})
		log.Println("ERROR: Couldn't Bind chat creation JSON")
		return
	}
	if err = validation.IsValidChat(&chat); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "JSON no válido"})
		log.Printf("ERROR: %v\n", err)
		return
	}

	// - Chat Creation -
	sessionToken := SessionID(c)
	chatDB, err := postChatDB(c, h, &chat, h.sessions[sessionToken])
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "error interno de servidor"})
		log.Printf("ERROR: Failed postChatDB... %v\n", err)
		return
	}

	users, err := getUserSlice(c, h, chat.UserIDs)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "error interno de servidor"})
		log.Printf("ERROR: Failed getUserSlice...%v\n", err)
		return
	}
	chatDB.Participants = users

	// - Notifying all chat users via ws -
	if chat.Name == "" {
		chatDB.Name = h.sessions[sessionToken].GetUserAlias()
	}
	var newChat Notification.NewChat = Notification.NewChat{Chat: &chatDB}

	err = newChat.Notify(c.Request.Context(), h.DB, h.sessions)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "error interno de servidor"})
		log.Printf("ERROR: Error notificando a los usuarios de un nuevo chat :( -> %v\n", err)
		return
	}

	//log.Printf("NEW CHAT: %v\n\n\n", chatDB)
	c.JSON(http.StatusCreated, chatDB)
}


// - WS Handler----------------------------------------------------------------

func (h *Hub) sendPreviousMsgs(chatsInfo *[]models.Chat, priorMsgs *[]models.ChatView, s *session.Session) {

	for _, chatInfo := range *chatsInfo {
		s.SendChatInfo <- &chatInfo
	}

	for _, msg := range *priorMsgs {
		s.SendMsg <- &msg
	}
}

/* Websocket handler. Upgrades the connection and creates read and write goroutines */
func (h *Hub) handleWS(c *gin.Context) {

	// Upgrading connection.
	wsconn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("ERROR UPGRADING HTTP CONECTION: %v\n", err)
		return
	}
	// First, we authenticate the user by their session cookie.
	sessionToken := SessionID(c)

	user, err := dbp.SelectUserFromToken(c.Request.Context(), h.DB, sessionToken)
	if err != nil {
		log.Printf("ERROR: There was some problem retrieving needed information from the petition...\n")
		wsconn.Close()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := session.NewSession(sessionToken, wsconn, &user, &cancel)

	chatInfo, priorMsgs, err := dbp.SelectAllChatsOfUser(ctx, h.DB, s.GetID())
	if err != nil {
		log.Printf("ERROR RETRIEVING OLD MSGS FOR USER %v\n", s.GetID())
		return
	}
	if err := h.Join(ctx, &s); err != nil {
		log.Println(err)
		return
	}
	go s.ReadFromWS(ctx, h, h.DB)
	go s.WriteToWS(ctx)

	h.sendPreviousMsgs(&chatInfo, &priorMsgs, &s)
}
