const express = require("express");
const Database = require("better-sqlite3");
const fs = require("fs");
const path = require("path");

const app = express();
const PORT = 8003;

app.use(express.json());

const DB_PATH = process.env.DB_PATH || "/data/products.db";

fs.mkdirSync(path.dirname(DB_PATH), { recursive: true });

const db = new Database(DB_PATH);

db.pragma("journal_mode = WAL");

// Inicialización de SQLite
db.exec(`
    CREATE TABLE IF NOT EXISTS products (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        description TEXT NOT NULL DEFAULT '',
        price REAL NOT NULL CHECK(price >= 0),
        stock INTEGER NOT NULL CHECK(stock >= 0),
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP
    )
`);

// Validación de productos
function validProduct(product) {
    return (
        typeof product.name === "string" &&
        product.name.trim().length > 0 &&
        typeof product.price === "number" &&
        Number.isFinite(product.price) &&
        product.price >= 0 &&
        Number.isInteger(product.stock) &&
        product.stock >= 0 &&
        (
            product.description === undefined ||
            typeof product.description === "string"
        )
    );
}

// Estado del servicio
app.get("/health", (req, res) => {
    db.prepare("SELECT 1").get();

    res.json({
        service: "products-api",
        status: "healthy"
    });
});

// Registrar producto
app.post("/products", (req, res) => {
    const product = req.body;

    if (!validProduct(product)) {
        return res.status(400).json({
            message: "Invalid product information"
        });
    }

    const result = db.prepare(`
        INSERT INTO products
        (name, description, price, stock)
        VALUES (?, ?, ?, ?)
    `).run(
        product.name.trim(),
        product.description || "",
        product.price,
        product.stock
    );

    const created = db.prepare(`
        SELECT * FROM products WHERE id = ?
    `).get(result.lastInsertRowid);

    res.status(201).json(created);
});

// Consultar todos los productos
app.get("/products", (req, res) => {
    const products = db.prepare(`
        SELECT * FROM products ORDER BY id
    `).all();

    res.json(products);
});

// Consultar producto por ID
app.get("/products/:id", (req, res) => {
    const product = db.prepare(`
        SELECT * FROM products WHERE id = ?
    `).get(req.params.id);

    if (!product) {
        return res.status(404).json({
            message: "Product not found"
        });
    }

    res.json(product);
});

// Actualizar producto
app.put("/products/:id", (req, res) => {
    const product = req.body;

    if (!validProduct(product)) {
        return res.status(400).json({
            message: "Invalid product information"
        });
    }

    const result = db.prepare(`
        UPDATE products
        SET name = ?, description = ?,
            price = ?, stock = ?
        WHERE id = ?
    `).run(
        product.name.trim(),
        product.description || "",
        product.price,
        product.stock,
        req.params.id
    );

    if (result.changes === 0) {
        return res.status(404).json({
            message: "Product not found"
        });
    }

    const updated = db.prepare(`
        SELECT * FROM products WHERE id = ?
    `).get(req.params.id);

    res.json(updated);
});

// Eliminar producto
app.delete("/products/:id", (req, res) => {
    const result = db.prepare(`
        DELETE FROM products WHERE id = ?
    `).run(req.params.id);

    if (result.changes === 0) {
        return res.status(404).json({
            message: "Product not found"
        });
    }

    res.json({
        message: "Product deleted successfully"
    });
});

// Rutas inexistentes
app.use((req, res) => {
    res.status(404).json({
        message: "Endpoint not found"
    });
});

// Manejo centralizado de errores
app.use((err, req, res, next) => {
    console.error(err.message);

    if (err.type === "entity.parse.failed") {
        return res.status(400).json({
            message: "Invalid JSON"
        });
    }

    res.status(500).json({
        message: "Internal server error"
    });
});

// Iniciar servidor
app.listen(PORT, "0.0.0.0", () => {
    console.log(`Products API running on port ${PORT}`);
});