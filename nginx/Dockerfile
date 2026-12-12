FROM nginx:1.27-alpine
RUN apk add --no-cache openssl
COPY gen-cert.sh /docker-entrypoint.d/40-gen-cert.sh
RUN chmod +x /docker-entrypoint.d/40-gen-cert.sh