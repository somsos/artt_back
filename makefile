go_pkg = /home/m51/go/pkg/mod/cache/
path = $(shell pwd)
exe_name = artt_server.exe
current_date = $(shell date "+%FT%H-%M-%S")

back_create_backup:
	tar -czf ./backups/$(current_date)-backup-backend.tar.gz ./dist

back_build_for_alpine:
	make back_create_backup

	rm -f -r -v ./dist/
	mkdir ./dist
	mkdir ./dist/data
	mkdir ./dist/templates
	mkdir ./dist/public

	docker run --detach --rm --name go_builder \
		-v $(path):/src \
		-v $(go_pkg):/go/pkg/mod/cache \
		-w /src \
		-e GOOS=linux \
		-e GOARCH=amd64 \
		-e CGO_ENABLED=0 \
		golang:1.19-alpine3.16 \
		sh -c "go test ./... && go build -v -o ./dist/$(exe_name) ."
	
	cp -v docker.env ./dist/.env
	cp -v -r ./data ./dist/
	cp -v -r ./templates ./dist/
	cp -v -r ./public ./dist/

back_start:
	docker run --detach --rm --name artt_web_server \
		-v $(path)/dist:/dist \
		-w /dist \
		-p 80:80 \
		--network artt_net \
		alpine:3.16 \
		./$(exe_name)

back_stop:
	docker stop artt_web_server || true

