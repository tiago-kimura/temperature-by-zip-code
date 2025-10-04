FROM golang:1.22.3-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/temperature

FROM gcr.io/distroless/static-debian11
COPY --from=build /server /server
EXPOSE 8080
ENV PORT=8080
ENTRYPOINT ["/server"]