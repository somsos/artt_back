go_pkg = /home/m51/go/pkg/mod/cache/
path = $(shell pwd)
path_project = /dist

#Warning: duplicated, if you will change here change also in makefile of front
exe_name = artt_server.exe

current_date = $(shell date "+%FT%H-%M-%S")


back_create_backup:
	mkdir $(path_project)/backups || true
	tar -czf --exclude='**/node_modules/*' $(path_project)/backups/$(current_date)-backup-backend.tar.gz $(path_project)

back_build_for_alpine:

	rm -f -v $(path_project)/$(exe_name)
	rm -f -r -v $(path_project)/data && mkdir -v $(path_project)/data
	rm -f -r -v $(path_project)/templates && mkdir -v $(path_project)/templates
	rm -f -r -v $(path_project)/public && mkdir -v $(path_project)/public

	docker run --rm --name go_builder \
		-v $(path):/src \
		-v $(go_pkg):/go/pkg/mod/cache \
		-w /src \
		-e GOOS=linux \
		-e GOARCH=amd64 \
		-e CGO_ENABLED=0 \
		golang:1.19-alpine3.16 \
		sh -c "go test ./... && go build -v -o ./$(exe_name) ."
	
	cp -v ./$(exe_name) $(path_project)/$(exe_name)
	cp -v ./docker.env $(path_project)/.env
	cp -v -r ./data $(path_project)/
	cp -v -r ./templates $(path_project)/

back_start:
#Warning: duplicated, if you will change here change also in makefile of front
	docker run --detach --rm --name artt_web_server \
		-v $(path_project):/dist \
		-w $(path_project) \
		-p 80:80 \
		--network artt_net \
		alpine:3.16 \
		./$(exe_name)
	

back_stop:
#Warning: duplicated, if you will change here change also in makefile of front
	docker stop artt_web_server || true

