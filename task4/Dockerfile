FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG SERVICE
RUN CGO_ENABLED=0 go build -trimpath -o /server ./cmd/$SERVICE

FROM scratch
COPY --from=build /server /server
USER 10001
ENTRYPOINT ["/server"]
