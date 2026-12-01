FROM golang:1.25-alpine AS build
WORKDIR /src
COPY services/priority/go.mod services/priority/go.sum ./
RUN go mod download
COPY services/priority .
RUN CGO_ENABLED=0 go build -o /priority ./cmd/priority

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /priority /priority
EXPOSE 50051
ENTRYPOINT ["/priority"]
