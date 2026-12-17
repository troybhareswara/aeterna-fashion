#!/usr/bin/env bash
set -euo pipefail
umask 022

ARCHIVE="/var/cache/aeterna-stage/aeterna-release.tar.gz"
if [[ ! -f "$ARCHIVE" || -L "$ARCHIVE" ]]; then
  echo "error: missing regular release archive at $ARCHIVE" >&2
  exit 1
fi

STAGE="$(mktemp -d /var/cache/aeterna-stage/unpack.XXXXXX)"
cleanup() {
  rm -rf "$STAGE"
}
trap cleanup EXIT

tar -xzf "$ARCHIVE" -C "$STAGE"

if [[ ! -f "$STAGE/bin/aeterna-server" || ! -f "$STAGE/public/index.html" ]]; then
  echo "error: release archive is missing bin/aeterna-server or public/index.html" >&2
  exit 1
fi

mkdir -p /opt/aeterna/bin /var/lib/aeterna/data /var/lib/aeterna/data/proofs /var/lib/aeterna/media
chown -R aeterna:aeterna /var/lib/aeterna
chmod 750 /var/lib/aeterna/data /var/lib/aeterna/data/proofs
chmod 755 /var/lib/aeterna/media

install -o root -g root -m 0755 "$STAGE/bin/aeterna-server" /opt/aeterna/bin/aeterna-server.new
mv -f /opt/aeterna/bin/aeterna-server.new /opt/aeterna/bin/aeterna-server

rm -rf /var/www/aeterna.new
mkdir -p /var/www/aeterna.new
cp -a "$STAGE/public/." /var/www/aeterna.new/
chown -R root:root /var/www/aeterna.new
chmod -R u=rwX,go=rX /var/www/aeterna.new

rm -rf /var/www/aeterna.prev
if [[ -d /var/www/aeterna ]]; then
  mv /var/www/aeterna /var/www/aeterna.prev
fi
mv /var/www/aeterna.new /var/www/aeterna
rm -rf /var/www/aeterna.prev

rm -f "$ARCHIVE"

systemctl restart aeterna.service

for _ in $(seq 1 15); do
  if curl -fsS http://127.0.0.1:8080/api/health >/dev/null 2>&1; then
    echo "AETERNA RELEASE DEPLOYED AND HEALTHY"
    exit 0
  fi
  sleep 1
done

echo "error: aeterna.service failed healthcheck after restart" >&2
journalctl -u aeterna.service -n 30 --no-pager >&2 || true
exit 1
