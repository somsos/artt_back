
#tag as alpine_3-16_curl:1
FROM alpine:3.16

RUN apk add curl

#by default alpine use a older grep, so re-install
RUN apk del grep
RUN apk add grep
