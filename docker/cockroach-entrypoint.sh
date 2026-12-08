#!/bin/sh
set -eu

certs_dir=/cockroach/certs
cockroach=/cockroach/cockroach

if [ ! -f "$certs_dir/ca.crt" ]; then
  mkdir -p "$certs_dir"
  "$cockroach" cert create-ca --certs-dir="$certs_dir" --ca-key="$certs_dir/ca.key"
  "$cockroach" cert create-node db localhost 127.0.0.1 --certs-dir="$certs_dir" --ca-key="$certs_dir/ca.key"
  "$cockroach" cert create-client root --certs-dir="$certs_dir" --ca-key="$certs_dir/ca.key"
  "$cockroach" cert create-client runtime --certs-dir="$certs_dir" --ca-key="$certs_dir/ca.key"
  "$cockroach" cert create-client migrator --certs-dir="$certs_dir" --ca-key="$certs_dir/ca.key"
fi

mkdir -p /runtime-certs
cp "$certs_dir/ca.crt" /runtime-certs/ca.crt
cp "$certs_dir/client.runtime.crt" /runtime-certs/client.runtime.crt
cp "$certs_dir/client.runtime.key" /runtime-certs/client.runtime.key
chmod 0444 /runtime-certs/ca.crt /runtime-certs/client.runtime.crt
chmod 0400 /runtime-certs/client.runtime.key

"$cockroach" start-single-node \
  --certs-dir="$certs_dir" \
  --listen-addr=0.0.0.0:26257 \
  --advertise-addr=db:26257 \
  --http-addr=0.0.0.0:8080 &
server_pid=$!
trap 'kill -TERM "$server_pid" 2>/dev/null || true; wait "$server_pid"' INT TERM

until "$cockroach" sql --certs-dir="$certs_dir" --host=localhost:26257 --execute='SELECT 1' >/dev/null 2>&1; do
  if ! kill -0 "$server_pid" 2>/dev/null; then
    wait "$server_pid"
    exit 1
  fi
  sleep 1
done

"$cockroach" sql --certs-dir="$certs_dir" --host=localhost:26257 --execute='
  CREATE DATABASE IF NOT EXISTS pure_erp;
  CREATE ROLE IF NOT EXISTS runtime;
  CREATE ROLE IF NOT EXISTS migrator;
  ALTER ROLE runtime WITH LOGIN;
  ALTER ROLE migrator WITH LOGIN;
  GRANT CONNECT ON DATABASE pure_erp TO runtime, migrator;
  GRANT CREATE ON DATABASE pure_erp TO migrator;
  GRANT USAGE ON SCHEMA public TO runtime, migrator;
  GRANT CREATE ON SCHEMA public TO migrator;
'

wait "$server_pid"
