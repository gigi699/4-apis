import os
import sqlite3
import hashlib
import secrets

from contextlib import contextmanager
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

app = FastAPI(title="Users API", version="1.0.0")

DB_PATH = os.getenv("DB_PATH", "/data/users.db")


# Conexión a SQLite
@contextmanager
def get_db():
    conn = sqlite3.connect(DB_PATH)
    conn.row_factory = sqlite3.Row
    try:
        with conn:
            yield conn
    finally:
        conn.close()


# Inicialización de la base de datos
os.makedirs(os.path.dirname(DB_PATH) or ".", exist_ok=True)

with get_db() as conn:
    conn.execute("""
        CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL,
            email TEXT NOT NULL UNIQUE,
            password TEXT NOT NULL
        )
    """)


# Modelo de usuario
class User(BaseModel):
    name: str = Field(min_length=1)
    email: str = Field(min_length=3)
    password: str = Field(min_length=8)


# Protección de contraseñas
def hash_password(password):
    salt = secrets.token_hex(16)
    hashed = hashlib.pbkdf2_hmac(
        "sha256",
        password.encode(),
        bytes.fromhex(salt),
        600000
    ).hex()

    return f"{salt}:{hashed}"


# Estado del servicio
@app.get("/health")
def health():
    return {"service": "users-api", "status": "healthy"}


# Registrar usuario
@app.post("/users", status_code=201)
def create_user(user: User):
    try:
        with get_db() as conn:
            cursor = conn.execute(
                "INSERT INTO users (name, email, password) VALUES (?, ?, ?)",
                (user.name, user.email, hash_password(user.password))
            )

            return {
                "id": cursor.lastrowid,
                "name": user.name,
                "email": user.email
            }

    except sqlite3.IntegrityError:
        raise HTTPException(409, "Email already registered")


# Consultar todos los usuarios
@app.get("/users")
def get_users():
    with get_db() as conn:
        users = conn.execute(
            "SELECT id, name, email FROM users"
        ).fetchall()

        return [dict(user) for user in users]


# Consultar usuario por ID
@app.get("/users/{user_id}")
def get_user(user_id: int):
    with get_db() as conn:
        user = conn.execute(
            "SELECT id, name, email FROM users WHERE id = ?",
            (user_id,)
        ).fetchone()

        if user is None:
            raise HTTPException(404, "User not found")

        return dict(user)


# Actualizar usuario
@app.put("/users/{user_id}")
def update_user(user_id: int, user: User):
    try:
        with get_db() as conn:
            cursor = conn.execute(
                """
                UPDATE users
                SET name = ?, email = ?, password = ?
                WHERE id = ?
                """,
                (
                    user.name,
                    user.email,
                    hash_password(user.password),
                    user_id
                )
            )

            if cursor.rowcount == 0:
                raise HTTPException(404, "User not found")

            return {
                "id": user_id,
                "name": user.name,
                "email": user.email
            }

    except sqlite3.IntegrityError:
        raise HTTPException(409, "Email already registered")


# Eliminar usuario
@app.delete("/users/{user_id}")
def delete_user(user_id: int):
    with get_db() as conn:
        cursor = conn.execute(
            "DELETE FROM users WHERE id = ?",
            (user_id,)
        )

        if cursor.rowcount == 0:
            raise HTTPException(404, "User not found")

        return {"message": "User deleted successfully"}