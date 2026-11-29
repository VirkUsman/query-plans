FROM golang:1.23 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/planbench ./cmd/planbench

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/planbench /planbench
ENTRYPOINT ["/planbench"]
