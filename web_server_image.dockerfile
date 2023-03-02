
#docker build --tag alpine_3-16_curl:1 -f ./web_server_image.dockerfile /artt/dep/
#docker run -ti --rm alpine_3-16_curl:1 sh
FROM alpine:3.16

RUN apk add curl

#by default alpine use a older grep, so re-install
RUN apk del grep
RUN apk add grep

COPY ./postal_codes_db.txt /artt/dep/postal_codes_db.txt
