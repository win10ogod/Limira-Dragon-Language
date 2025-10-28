.PHONY: proto server desktop web

proto:
@scripts/generate_proto.sh

server:
@cd server && go build ./...

desktop:
@cd clients/desktop && go build ./...

web:
@cd clients/web && npm run build

