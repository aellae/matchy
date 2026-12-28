FROM node:26-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27-alpine AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY migrations ./migrations
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/ ./cmd/api ./cmd/seed && mkdir /out/uploads

# No shell or package manager, and not root: little to use for an intruder.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=server /out/api /out/seed /usr/local/bin/
COPY --from=web /web/dist /srv/web
# A new volume takes over this owner, so the server can write to it.
COPY --from=server --chown=65532:65532 /out/uploads /data/uploads
ENV WEB_DIR=/srv/web
ENTRYPOINT ["/usr/local/bin/api"]
CMD ["serve"]
