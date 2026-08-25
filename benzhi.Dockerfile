FROM golang:1.26.2
ENV GOPROXY=off GOSUMDB=off GOFLAGS=-mod=vendor
WORKDIR /srv/beaconmesh
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor -o /usr/local/bin/beaconmesh ./cmd/beaconmesh
EXPOSE 8080
CMD ["/usr/local/bin/beaconmesh"]
