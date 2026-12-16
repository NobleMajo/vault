### BASE
FROM golang:latest AS base

WORKDIR /app

### LOCAL
FROM base AS local

ENV HOME /home/tester
RUN groupadd -g 1000 tester \
    && useradd -u 1000 -g 1000 -m tester

RUN go install github.com/air-verse/air@v1
RUN echo 'export PS1="\u@go-container:\w\$ "' >> /etc/bash.bashrc

ENTRYPOINT air

### BASE DEPLOY
FROM base AS base-deploy
COPY . .
RUN get() { sed -n "s/^ *\"$1\": *\"\([^\"]*\)\".*/\1/p" .mgo/go.jsonc; } \
	&& go build -buildvcs=false -o /app/appbin \
		-ldflags "-X main.Version=$(get version) -X main.Commit=$(git rev-parse --short HEAD 2>/dev/null || echo no-commit) -X main.DisplayName=$(get displayname) -X main.ShortName=$(get shortname)" \
		.

### DEPLOY
FROM ubuntu:latest AS deploy

RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates \
	&& rm -rf /var/lib/apt/lists/* \
	&& mkdir -p /app/data \
	&& chown -R 1000:1000 /app \
	&& chmod -R 755 /app

WORKDIR /app
USER 1000:1000

COPY --from=base-deploy --chown=1000:1000 \
	/app/appbin /usr/local/bin/appbin

CMD ["appbin"]