#!/bin/sh
set -e
DIR=/etc/nginx/certs
if [ ! -f "$DIR/server.crt" ]; then
  mkdir -p "$DIR"
  SAN="DNS:localhost,IP:127.0.0.1"
  [ -n "$CERT_IP" ] && SAN="$SAN,IP:$CERT_IP"
  openssl req -x509 -newkey rsa:2048 -nodes -days 365 \
    -keyout "$DIR/server.key" -out "$DIR/server.crt" \
    -subj "/CN=pakito" -addext "subjectAltName=$SAN"
  chmod 600 "$DIR/server.key"
fi