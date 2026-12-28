#!/usr/bin/env bash
# Builds the committed HEAD and deploys it to the droplet behind Caddy.
#
# The droplet runs /opt/tnyk/app as tnyk.service, listening on 127.0.0.1:19132,
# with its .env and SQLite database in /opt/tnyk. Each deploy backs up the
# database to /opt/tnyk/storage/backups and keeps the previous binary and
# assets as app.prev and public.prev.
#
# --rollback swaps app and public with app.prev and public.prev and restarts,
# so running it again undoes the rollback. It doesn't touch the database: if
# the rolled-back deploy migrated it, restore a backup by hand.
#
# Usage: deploy/deploy.sh [--skip-tests | --rollback]
set -euo pipefail

host=${DEPLOY_HOST:-tnyk.pbbgaming.com}
dir=/opt/tnyk
url=https://tnyk.pbbgaming.com

cd "$(dirname "$0")/.."

# Shell for the droplet that restarts tnyk and waits for it to answer /up.
restart='
# Older releases may still point Vite at a local development server.
rm -f public/hot
systemctl restart tnyk
for _ in $(seq 20); do
	curl -fs -o /dev/null http://127.0.0.1:19132/up && exit 0
	sleep 0.5
done
echo "tnyk did not come up; recent logs:" >&2
journalctl -u tnyk -n 30 --no-pager >&2
exit 1
'

if [[ ${1:-} == --rollback ]]; then
	echo "==> Rolling back $host to the previous deploy"
	ssh "$host" bash -s <<EOF
set -euo pipefail
cd $dir
if [[ ! -e app.prev || ! -d public.prev ]]; then
	echo "No previous deploy to roll back to (need app.prev and public.prev)." >&2
	exit 1
fi
mv app app.swap && mv app.prev app && mv app.swap app.prev
mv public public.swap && mv public.prev public && mv public.swap public.prev
echo "The database was not rolled back. Newest backup: \$(ls -1t storage/backups/database-*.sqlite 2>/dev/null | head -1)"
$restart
EOF
	curl -fsS -o /dev/null "$url/up"
	echo "==> Rolled back $url; run --rollback again to undo"
	exit 0
fi

if [[ -n $(git status --porcelain) ]]; then
	echo "Commit or stash your changes first; deploys ship the committed HEAD." >&2
	exit 1
fi
commit=$(git rev-parse --short HEAD)

if [[ ${1:-} != --skip-tests ]]; then
	echo "==> Testing $commit"
	go vet ./...
	go test ./...
fi

echo "==> Building $commit for linux/amd64"
build=$(mktemp -d)
trap 'rm -rf "$build"' EXIT
npm run build >/dev/null
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$build/app" .

echo "==> Uploading to $host"
ssh "$host" "cd $dir && rm -rf public.prev && cp -a public public.prev"
# Add the new assets alongside the old ones, so pages the running server
# renders keep working until it restarts. Stale assets are removed afterwards.
rsync -az --exclude=/hot public/ "$host:$dir/public/"
rsync -az "$build/app" "$host:$dir/app.new"

echo "==> Backing up the database, migrating, and restarting"
ssh "$host" bash -s <<EOF
set -euo pipefail
cd $dir
mkdir -p storage/backups
sqlite3 storage/database.sqlite ".backup storage/backups/database-\$(date -u +%Y%m%dT%H%M%SZ)-$commit.sqlite"
ls -1t storage/backups/database-*.sqlite | tail -n +11 | xargs -r rm --
cp -p app app.prev
mv app.new app
chown -R tnyk:tnyk $dir
sudo -u tnyk ./app migrate --force
$restart
EOF

rsync -az --delete --exclude=/hot public/ "$host:$dir/public/"
ssh "$host" chown -R tnyk:tnyk "$dir/public"

curl -fsS -o /dev/null "$url/up"
echo "==> Deployed $commit to $url"
