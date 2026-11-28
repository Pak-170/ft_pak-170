# Registro
curl -i -c cookies.txt -X POST localhost:8080/api/register \
  -d "username=ana&password=12345678&alias=anita"

# Sesión tras el registro
curl -i -b cookies.txt localhost:8080/api/me

# Logout y comprobación (204 y luego 401)
curl -i -b cookies.txt -X POST localhost:8080/api/logout
curl -i -b cookies.txt localhost:8080/api/me

# Login
curl -i -c cookies.txt -X POST localhost:8080/api/login \
  -d "username=ana&password=12345678"

# Sesión, logout final y comprobación (200, 204, 401)
curl -i -b cookies.txt localhost:8080/api/me
curl -i -b cookies.txt -X POST localhost:8080/api/logout
curl -i -b cookies.txt localhost:8080/api/me

# Sesion con 2FA
API=localhost:8080
rm -f cookies.txt

# 1. Usuario nuevo (inicia sesión)
curl -i -c cookies.txt -X POST $API/api/register -d "username=totp1&password=12345678"

# 2. Setup: guarda el "secret" que devuelve (el qr_png es larguísimo, lo omito)
curl -s -b cookies.txt -X POST $API/api/me/2fa/setup | python3 -c "import sys,json; d=json.load(sys.stdin); print(d['secret']); print(d['otpauth_url'])"
SECRET=<el secret>

# 3. Confirmar con el primer código
curl -i -b cookies.txt -X POST $API/api/me/2fa/enable -d "code=$(oathtool --totp -b $SECRET)"
# 200 {"totp_enabled":true}

# 4. Cerrar sesión y volver a entrar: ahora pide el segundo paso
curl -i -b cookies.txt -X POST $API/api/logout
curl -i -c mfa.txt -X POST $API/api/login -d "username=totp1&password=12345678"
# 200 {"mfa_required":true} y Set-Cookie: mfa=...

# 5. Segundo paso. Si acabas de usar el código del paso 3, espera al siguiente
#    intervalo (hasta 30 s): un código ya usado se rechaza a propósito.
curl -i -b mfa.txt -c cookies.txt -X POST $API/api/login/2fa -d "code=$(oathtool --totp -b $SECRET)"
# 200 con el usuario y Set-Cookie: session=...

curl -i -b cookies.txt $API/api/me      # 200