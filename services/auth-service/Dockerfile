FROM golang:1.27-bookworm AS build
WORKDIR /build/auth
COPY services/auth-service/go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /build/auth/exe ./services/auth-service/cmd/main.go

FROM alpine:3.20
WORKDIR /GoFrame/auth
COPY --from=build /build/auth/exe .
#COPY --from=build /build/docs ./docs
CMD ["/GoFrame/auth/exe"]