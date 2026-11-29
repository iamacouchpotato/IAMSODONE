FROM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/iamsodone .

FROM alpine:3.21
RUN addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/iamsodone ./iamsodone
ENV PORT=8080
EXPOSE 8080
USER app
ENTRYPOINT ["./iamsodone"]
