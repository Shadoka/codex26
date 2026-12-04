# codex26

This repository contains two demo applications for the Codex26.

The codex-app provides several endpoints to demonstrate various capabilities. The codex-query-app was simply
meant to be another application to demonstrate tracing across several applications with Jaeger.

You can build and start both applications like this (example: codex-app):
```
cd codex-app/
go build
./codex-app
```

To execute the docker-compose, simple use the standard command:
```
cd compose/
docker-compose up -d
```

Keep in mind that you have to unseal vault before use. The application also expects a certain vault configuration present,
if there is need for this configuration I'll be happy to supplement this configuration on demand.