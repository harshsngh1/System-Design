# Everything about Docker:

### How to Reduce sixe of Docker image
Reducing the size of a Docker image can improve efficiency in terms of storage, build times, and deployment speed.
-  Use a Smaller Base Image
    - Alpine Linux: Start with a minimal base image like alpine, which is much smaller than traditional base images like ubuntu or debian.
    - > FROM alpine:latest
- Multi-Stage Builds : This allows you to use a larger image for building your application (e.g., with all necessary tools) and then copy only the necessary artifacts to a smaller runtime image.
```
# Stage 1: Build stage
FROM golang:1.20-alpine AS build

WORKDIR /app
COPY . .
RUN go build -o myapp

# Stage 2: Runtime stage
FROM alpine:latest
WORKDIR /app
COPY --from=build /app/myapp .
CMD ["./myapp"]
```
This approach compiles the application in a full Go environment and then copies only the compiled binary to a minimal runtime image.
- Use .dockerignore File
    - Use a .dockerignore file to exclude unnecessary files and directories from the build context (similar to .gitignore).