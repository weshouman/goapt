# Use an official Go runtime as a parent image
FROM golang:1.21.1

# Set the working directory to /app
WORKDIR /app

# Copy the current directory contents into the container at /app
COPY . /app

# Build the goapt application
RUN go mod download
RUN go build -o goapt ./cmd/goapt
#RUN go build -mod=mod -o goapt ./cmd/goapt

# Define the command to run the application
CMD ["./goapt"]
