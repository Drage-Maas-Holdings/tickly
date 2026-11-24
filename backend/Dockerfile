# The API image: a static Go binary on distroless, running as a user with no shell.
# `make image` builds it and pushes it to the registry on runner (localhost:5000).
FROM golang:1.27.4-trixie AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/server /server
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/server"]
