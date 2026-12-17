#!/usr/bin/env bash
set -euo pipefail

if [ ! -f /swapfile ]; then
  fallocate -l 2G /swapfile
  chmod 600 /swapfile
  mkswap /swapfile
fi
if ! swapon --show | grep -q '/swapfile'; then
  swapon /swapfile
fi
if ! grep -q '^/swapfile ' /etc/fstab; then
  echo '/swapfile none swap sw 0 0' >> /etc/fstab
fi

cat >/etc/sysctl.d/99-aeterna-memory.conf <<'EOF'
vm.swappiness=10
vm.vfs_cache_pressure=50
EOF
sysctl --system >/dev/null

export DEBIAN_FRONTEND=noninteractive
cloud-init status --wait >/dev/null 2>&1 || true
# Wait up to 120s if Ubuntu first-boot background apt-daily holds the dpkg lock.
apt-get update -y -o DPkg::Lock::Timeout=120
apt-get install -y -o DPkg::Lock::Timeout=120 ufw fail2ban unattended-upgrades caddy sqlite3 curl

cat >/etc/ssh/sshd_config.d/99-aeterna-hardening.conf <<'EOF'
PermitRootLogin no
PasswordAuthentication no
KbdInteractiveAuthentication no
X11Forwarding no
MaxAuthTries 4
EOF
sshd -t
# Ubuntu 24.04 uses ssh.service rather than the older sshd.service alias.
systemctl reload ssh || systemctl reload sshd

ufw default deny incoming
ufw default allow outgoing
ufw limit 22/tcp
ufw allow 80/tcp
ufw allow 443/tcp
ufw allow 443/udp
ufw --force enable

# Ubuntu 24.04 omits /var/log/auth.log by default, so fail2ban must read systemd journal.
cat >/etc/fail2ban/jail.d/aeterna-sshd.local <<'EOF'
[sshd]
enabled = true
port = ssh
maxretry = 5
findtime = 10m
bantime = 1h
backend = systemd
EOF
systemctl enable --now fail2ban
systemctl restart fail2ban

if ! id -u aeterna >/dev/null 2>&1; then
  useradd --system --no-create-home --shell /usr/sbin/nologin aeterna
fi

if ! getent group aeternastage >/dev/null 2>&1; then
  groupadd --system aeternastage
fi

if ! id -u aeternadeploy >/dev/null 2>&1; then
  useradd -m -s /bin/bash -G aeternastage aeternadeploy
else
  usermod -aG aeternastage aeternadeploy
fi

mkdir -p /opt/aeterna/bin /var/www/aeterna /var/lib/aeterna/data /var/lib/aeterna/data/proofs /var/lib/aeterna/media /etc/aeterna /var/cache/aeterna-stage
chown -R aeterna:aeterna /var/lib/aeterna
chmod 750 /var/lib/aeterna/data /var/lib/aeterna/data/proofs
chmod 755 /var/lib/aeterna/media /var/www/aeterna
chown root:aeterna /etc/aeterna
chmod 750 /etc/aeterna
chown root:aeternastage /var/cache/aeterna-stage
chmod 2770 /var/cache/aeterna-stage

if [ -f /tmp/install-release.sh ]; then
  install -o root -g root -m 0755 /tmp/install-release.sh /usr/local/sbin/aeterna-install-release
  printf '%s\n' 'aeternadeploy ALL=(root) NOPASSWD: /usr/local/sbin/aeterna-install-release' >/etc/sudoers.d/aeterna-deploy
  chmod 0440 /etc/sudoers.d/aeterna-deploy
  visudo -cf /etc/sudoers.d/aeterna-deploy
  rm -f /tmp/install-release.sh
fi

install -m 0644 /tmp/aeterna.service /etc/systemd/system/aeterna.service
install -m 0644 /tmp/Caddyfile /etc/caddy/Caddyfile
rm -f /tmp/aeterna.service /tmp/Caddyfile /tmp/setup-vps.sh

systemctl daemon-reload
systemctl enable aeterna.service
caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile
systemctl enable --now caddy
systemctl reload caddy

echo "--- VPS MEMORY & SWAP ---"
free -m
swapon --show
echo "--- SERVICES & FIREWALL ---"
ufw status
systemctl is-active fail2ban
systemctl is-active caddy
df -h /
