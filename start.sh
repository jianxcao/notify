pnpm --dir frontend build
cd ./backend
CONFIG_FILE=../config-test/config.yaml \
PLUGINS_DIR=../config-test/plugins \
STATIC_DIR=../frontend/dist \
PORT=8088 \
go run ./cmd/notify