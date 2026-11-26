package com.example.auth;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.web.bind.annotation.*;
import org.springframework.http.ResponseEntity;
import org.springframework.security.crypto.bcrypt.BCryptPasswordEncoder;

import jakarta.annotation.PostConstruct;

import java.sql.*;
import java.nio.file.*;
import java.util.*;

@SpringBootApplication
@RestController
public class AuthApplication {

    private final String dbPath = System.getenv()
        .getOrDefault("DB_PATH", "/data/auth.db");

    private final BCryptPasswordEncoder encoder =
        new BCryptPasswordEncoder();

    public static void main(String[] args) {
        SpringApplication.run(AuthApplication.class, args);
    }

    private Connection connect() throws SQLException {
        return DriverManager.getConnection(
            "jdbc:sqlite:" + dbPath
        );
    }

    // Inicialización de SQLite
    @PostConstruct
    public void init() throws Exception {

        Files.createDirectories(
            Path.of(dbPath).toAbsolutePath().getParent()
        );

        try (
            Connection conn = connect();
            Statement stmt = conn.createStatement()
        ) {

            stmt.executeUpdate("""
                CREATE TABLE IF NOT EXISTS credentials (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    email TEXT UNIQUE NOT NULL,
                    password TEXT NOT NULL
                )
            """);

            stmt.executeUpdate("""
                CREATE TABLE IF NOT EXISTS auth_logs (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    email TEXT NOT NULL,
                    success INTEGER NOT NULL,
                    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
                )
            """);

            // Credenciales de prueba
            try (PreparedStatement ps = conn.prepareStatement("""
                INSERT OR IGNORE INTO credentials
                (email, password) VALUES (?, ?)
            """)) {

                ps.setString(1, "admin@example.com");
                ps.setString(2, encoder.encode(
                    System.getenv().getOrDefault(
                        "AUTH_PASSWORD", "Admin12345"
                    )
                ));

                ps.executeUpdate();
            }
        }
    }

    // Estado del servicio
    @GetMapping("/health")
    public Map<String, String> health() {
        return Map.of(
            "service", "auth-api",
            "status", "healthy"
        );
    }

    // Modelo de login
    public record LoginRequest(
        String email,
        String password
    ) {}

    // Inicio de sesión
    @PostMapping("/login")
    public ResponseEntity<?> login(
        @RequestBody LoginRequest request
    ) throws SQLException {

        if (request.email() == null ||
            request.password() == null ||
            request.email().isBlank() ||
            request.password().isBlank()) {

            return ResponseEntity.badRequest().body(
                Map.of("message", "Email and password required")
            );
        }

        boolean valid = false;

        try (Connection conn = connect()) {

            try (PreparedStatement ps = conn.prepareStatement(
                "SELECT password FROM credentials WHERE email = ?"
            )) {

                ps.setString(1, request.email());

                try (ResultSet rs = ps.executeQuery()) {
                    if (rs.next()) {
                        valid = encoder.matches(
                            request.password(),
                            rs.getString("password")
                        );
                    }
                }
            }

            // Registrar intento de autenticación
            try (PreparedStatement ps = conn.prepareStatement("""
                INSERT INTO auth_logs (email, success)
                VALUES (?, ?)
            """)) {

                ps.setString(1, request.email());
                ps.setInt(2, valid ? 1 : 0);
                ps.executeUpdate();
            }
        }

        if (valid) {
            return ResponseEntity.ok(Map.of(
                "success", true,
                "message", "Login successful"
            ));
        }

        return ResponseEntity.status(401).body(Map.of(
            "success", false,
            "message", "Invalid credentials"
        ));
    }

    // Consultar registros de autenticación
    @GetMapping("/logs")
    public List<Map<String, Object>> logs()
        throws SQLException {

        List<Map<String, Object>> result =
            new ArrayList<>();

        try (
            Connection conn = connect();
            Statement stmt = conn.createStatement();
            ResultSet rs = stmt.executeQuery(
                "SELECT * FROM auth_logs ORDER BY id DESC"
            )
        ) {

            while (rs.next()) {
                result.add(Map.of(
                    "id", rs.getInt("id"),
                    "email", rs.getString("email"),
                    "success", rs.getInt("success") == 1,
                    "created_at", rs.getString("created_at")
                ));
            }
        }

        return result;
    }
}