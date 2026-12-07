package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"inventory-management-system/models"
)

func main() {

	// Koneksi database
	err := ConnectDB()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer DB.Close()

	// Route halaman utama
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/add", addHandler)
	http.HandleFunc("/edit", editHandler)
	http.HandleFunc("/update", updateHandler)
	http.HandleFunc("/delete", deleteHandler)
	http.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("static")),
		),
	)
	port := os.Getenv("PORT")
		if port == "" {
    port = "8080"
}

	log.Println("Inventory Management System")
	log.Println("Server berjalan di port " + port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// Menampilkan data barang
func homeHandler(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Mengambil data dari MySQL
	rows, err := DB.Query(
		"SELECT id, name, category, stock, price FROM products ORDER BY id",
	)

	if err != nil {
		http.Error(w, "Gagal mengambil data: "+err.Error(),
			http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var products []models.Product
	var totalStock int
	var totalValue float64

	for rows.Next() {
		var p models.Product

		err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Category,
			&p.Stock,
			&p.Price,
		)

		if err != nil {
			http.Error(w, "Gagal membaca data",
				http.StatusInternalServerError)
			return
		}

		products = append(products, p)

		totalStock += p.Stock
		totalValue += float64(p.Stock) * p.Price
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Gagal membaca hasil query",
			http.StatusInternalServerError)
		return
	}

	// Membuka template HTML
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template tidak ditemukan",
			http.StatusInternalServerError)
		return
	}

	// Mengirim data ke HTML
	data := map[string]interface{}{
		"Products":   products,
		"TotalStock": totalStock,
		"TotalValue": totalValue,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		log.Println("Gagal menampilkan template:", err)
	}
}

func addHandler(w http.ResponseWriter, r *http.Request) {

	// Menampilkan halaman form
	if r.Method == http.MethodGet {

		tmpl, err := template.ParseFiles("templates/form.html")

		if err != nil {
			http.Error(w, "Template tidak ditemukan",
				http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, nil)
		return
	}

	// Memproses data form
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan",
			http.StatusMethodNotAllowed)
		return
	}

	name := r.FormValue("name")
	category := r.FormValue("category")
	stock, err := strconv.Atoi(r.FormValue("stock"))

	if err != nil || stock < 0 {
		http.Error(w, "Stok harus berupa angka nol atau lebih",
			http.StatusBadRequest)
		return
	}

	price, err := strconv.ParseFloat(r.FormValue("price"), 64)

	if err != nil || price < 0 {
		http.Error(w, "Harga tidak valid",
			http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(name) == "" ||
		strings.TrimSpace(category) == "" {
		http.Error(w, "Nama dan kategori wajib diisi",
			http.StatusBadRequest)
		return
	}

	// Menyimpan data ke MySQL
	_, err = DB.Exec(
		"INSERT INTO products (name, category, stock, price) VALUES (?, ?, ?, ?)",
		name, category, stock, price,
	)

	if err != nil {
		http.Error(w, "Gagal menyimpan data: "+err.Error(),
			http.StatusInternalServerError)
		return
	}

	// Kembali ke halaman utama
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func editHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method tidak diizinkan",
			http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		http.Error(w, "ID barang tidak valid",
			http.StatusBadRequest)
		return
	}

	var p models.Product

	err = DB.QueryRow(
		"SELECT id, name, category, stock, price FROM products WHERE id = ?",
		id,
	).Scan(&p.ID, &p.Name, &p.Category, &p.Stock, &p.Price)

	if err != nil {
		http.Error(w, "Barang tidak ditemukan",
			http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/edit.html")
	if err != nil {
		http.Error(w, "Template tidak ditemukan",
			http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, p)
	if err != nil {
		log.Println("Gagal menampilkan form edit:", err)
	}
}

func updateHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan",
			http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Form tidak valid",
			http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "ID tidak valid",
			http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	category := strings.TrimSpace(r.FormValue("category"))

	stock, err := strconv.Atoi(r.FormValue("stock"))
	if err != nil || stock < 0 {
		http.Error(w, "Stok tidak valid",
			http.StatusBadRequest)
		return
	}

	price, err := strconv.ParseFloat(r.FormValue("price"), 64)
	if err != nil || price < 0 {
		http.Error(w, "Harga tidak valid",
			http.StatusBadRequest)
		return
	}

	if name == "" || category == "" {
		http.Error(w, "Nama dan kategori wajib diisi",
			http.StatusBadRequest)
		return
	}

	result, err := DB.Exec(
		`UPDATE products
         SET name = ?, category = ?, stock = ?, price = ?
         WHERE id = ?`,
		name, category, stock, price, id,
	)

	if err != nil {
		http.Error(w, "Gagal mengubah data",
			http.StatusInternalServerError)
		return
	}

	affected, err := result.RowsAffected()
	if err != nil || affected == 0 {
		http.Error(w, "Barang tidak ditemukan",
			http.StatusNotFound)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {

	// Hanya menerima POST
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan",
			http.StatusMethodNotAllowed)
		return
	}

	// Mengambil ID barang
	id, err := strconv.Atoi(r.FormValue("id"))

	if err != nil || id <= 0 {
		http.Error(w, "ID barang tidak valid",
			http.StatusBadRequest)
		return
	}

	// Menghapus barang dari MySQL
	result, err := DB.Exec(
		"DELETE FROM products WHERE id = ?",
		id,
	)

	if err != nil {
		http.Error(w, "Gagal menghapus barang",
			http.StatusInternalServerError)
		return
	}

	affected, err := result.RowsAffected()

	if err != nil {
		http.Error(w, "Gagal memeriksa hasil penghapusan",
			http.StatusInternalServerError)
		return
	}

	if affected == 0 {
		http.Error(w, "Barang tidak ditemukan",
			http.StatusNotFound)
		return
	}

	// Kembali ke halaman utama
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
