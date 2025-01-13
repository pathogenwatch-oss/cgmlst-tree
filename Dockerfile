FROM golang:1.22.1 AS build

#RUN apk add --no-cache --update gcc g++

COPY go.mod go.sum *.go /tmp/cgmlst-tree/

#ENV CGO_ENABLED=0

RUN cd /tmp/cgmlst-tree \
  && go build -o /cgps/cgmlst-tree \
  && chmod +x /cgps/cgmlst-tree

FROM python:3.12 AS prod

COPY requirements.txt /cgps/

RUN pip install --no-cache-dir -r /cgps/requirements.txt && \
    pip cache purge

COPY --from=build /cgps/cgmlst-tree /usr/local/bin/cgmlst-tree

COPY fastme /usr/local/bin/

COPY wrap_output.py entrypoint.sh /cgps/

RUN chmod +x /cgps/entrypoint.sh

WORKDIR /cgps

ENTRYPOINT ["./entrypoint.sh"]
