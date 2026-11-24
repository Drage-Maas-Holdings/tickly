# The staff web screen's image: a static Go binary on distroless, running as a user with no shell.
# `make image` builds it and pushes it to the registry on runner (localhost:5000).
FROM golang:1.27.4-trixie AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/web ./cmd/web

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/web /web
# distroless's nonroot user by number. runAsNonRoot refuses a pod whose image names its user,
# because the kubelet cannot check that a name is not root.
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/web"]
