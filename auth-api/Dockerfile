FROM maven:3.9-eclipse-temurin-21 AS build

WORKDIR /app

COPY pom.xml .

RUN mvn dependency:go-offline -B

COPY src ./src

RUN mvn clean package -DskipTests

FROM eclipse-temurin:21-jre

WORKDIR /app

COPY --from=build /app/target/auth-api-1.0.0.jar app.jar

RUN mkdir -p /data

ENV DB_PATH=/data/auth.db
ENV SERVER_PORT=8001

EXPOSE 8001

ENTRYPOINT ["java", "-jar", "app.jar"]