include .env

go_pkg = /home/m51/go/pkg/mod/cache/

path_this = $(shell pwd)
path_project = /artt
path_dist = $(path_project)/dist_$(ENV)

#Warning: duplicated, if you will change here change also in makefile of front
exe_name = artt_server.exe
name_container = artt_web_server_$(ENV)

current_date = $(shell date "+%Y_%m_%dT%H_%M_%S")


back_create_backup:
	tar -czf $(path_project)/backups/$(current_date).tar.gz -C $(path_dist) .

back_build_for_alpine:

	rm -f -v $(path_dist)/$(exe_name)
	rm -f -r -v $(path_dist)/data/*
	rm -f -r -v $(path_dist)/templates/*
	rm -f -r -v $(path_dist)/public/*

	docker run --rm --name go_builder_$(ENV) \
		-v $(path_this):/src \
		-v $(go_pkg):/go/pkg/mod/cache \
		-w /src \
		-e GOOS=linux \
		-e GOARCH=amd64 \
		-e CGO_ENABLED=0 \
		golang:1.19-alpine3.16 \
		sh -c "go test ./... && go build -v -o ./$(exe_name) ."
	
	mkdir $(path_dist) || true
	cp -v ./$(exe_name) $(path_dist)/$(exe_name)
	cp -v ./docker.env $(path_dist)/.env
	cp -v -r ./data $(path_dist)
	cp -v -r ./templates $(path_dist)

back_start:
#Warning: duplicated, if you will change here change also in makefile of front
	docker run --detach --rm --name $(name_container) \
		-v $(path_dist):/dist \
		-w /dist \
		-p $(PORT):$(PORT) \
		--network artt_net \
		alpine:3.16 \
		sh -c 'echo "192.168.1.93     artesaniastlaxco_local.com" >> /etc/hosts && ./$(exe_name)'
	

back_stop:
#Warning: duplicated, if you will change here change also in makefile of front
	docker stop $(name_container) || true

