#!/usr/bin/env bash
# Генерація PKI для mTLS Secure Alert Gateway (ПР-3, Рівень 1).
# Створює Root CA, сертифікат сервера (SAN localhost/127.0.0.1)
# та сертифікат клієнта (CN=dispatcher-agent-01).
set -euo pipefail
cd "$(dirname "$0")"

echo "[1/3] Генерація кореневого сертифіката (Root CA)..."
openssl req -x509 -newkey rsa:2048 -nodes -keyout ca.key -out ca.crt -days 365 -subj "/CN=MyRootCA"

echo "[2/3] Генерація сертифіката сервера (SAN=localhost,127.0.0.1)..."
openssl req -newkey rsa:2048 -nodes -keyout server.key -out server.csr -subj "/CN=localhost"
openssl x509 -req -in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out server.crt -days 365 \
  -extfile <(echo "subjectAltName=DNS:localhost,IP:127.0.0.1")

echo "[3/3] Генерація сертифіката клієнта (CN=dispatcher-agent-01)..."
openssl req -newkey rsa:2048 -nodes -keyout client.key -out client.csr -subj "/CN=dispatcher-agent-01"
openssl x509 -req -in client.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out client.crt -days 365

rm -f server.csr client.csr
echo "Готово. Сертифікати збережено в $(pwd)."
