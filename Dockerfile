FROM golang:latest AS build-stage
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /mmark

FROM gcr.io/distroless/base-debian13 AS build-release-stage
WORKDIR /
COPY --from=build-stage /mmark /mmark
WORKDIR /data
USER nonroot:nonroot
ENTRYPOINT ["/mmark"]
