FROM golang:alpine

LABEL MAINTAINER: "niangpmaxgatte@gmail.com, ivan,ndiayetapha7@gmail.com, oulam, djibsow " 

WORKDIR /app
COPY . /app

RUN go build -o serveur .

RUN apk update && apk add bash && apk add tree \
	rm -rf /var/cache/apk/* /tmp/*
RUN apk add --no-cache gcc musl-dev 
ADD . /app
EXPOSE 8080

CMD ["./serveur"]
