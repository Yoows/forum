FROM golang:alpine

LABEL MAINTAINER: "niangpmaxgatte@gmail.com, ivan,ndiayetapha7@gmail.com, oulam, djibsow " 

WORKDIR /app
COPY . /app

RUN go build -o serveur .

RUN apk update && apk add bash && apk add tree && apk add apt\
	rm -rf /var/cache/apk/* /tmp/*
RUN apt install sqlite3
EXPOSE 8080

CMD ["./serveur"]
