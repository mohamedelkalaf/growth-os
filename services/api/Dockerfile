FROM golang:1.23-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /api .
FROM alpine:3.20
COPY --from=build /api /api
EXPOSE 8080
CMD ["/api"]
