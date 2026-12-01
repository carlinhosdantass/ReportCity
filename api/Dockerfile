FROM eclipse-temurin:21-jdk AS build
WORKDIR /src
COPY gradlew gradlew.bat gradle.properties settings.gradle.kts build.gradle.kts ./
COPY gradle gradle
COPY protos protos
COPY api api
RUN chmod +x gradlew && ./gradlew --no-daemon :api:installDist -x test

FROM eclipse-temurin:21-jre
RUN apt-get update && apt-get install -y --no-install-recommends curl && rm -rf /var/lib/apt/lists/*
COPY --from=build /src/api/build/install/api /app
EXPOSE 8080
ENTRYPOINT ["/app/bin/api"]
