FROM golang:1.20-alpine3.18

LABEL MAINTAINER: "magniang, iyossang, moustapndiaye, oulam, djibsow " 

RUN mkdir /app

RUN apk update && apk add bash && apk add tree
RUN apk add --no-cache gcc musl-dev
ADD . /app
WORKDIR /app
RUN go build -o forum
RUN chmod +x prunescript.sh
ENTRYPOINT ["prunescript.sh"]
CMD ["./forum"]
