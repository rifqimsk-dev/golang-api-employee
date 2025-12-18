package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/rifqimsk-dev/golang-api-employee/config"
	"github.com/rifqimsk-dev/golang-api-employee/models"
)

func EmployeesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		getEmployees(w, r)
	case http.MethodPost:
		createEmployee(w, r)
	case http.MethodPut:
		updateEmployee(w, r)
	case http.MethodDelete:
		deleteEmployee(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getEmployees(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if id != "" {
		var emp models.Employee
		err := config.DB.QueryRow(
			"SELECT id, name, position, salary FROM employees WHERE id = ?",
			id,
		).Scan(&emp.ID, &emp.Name, &emp.Position, &emp.Salary)

		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Data tidak ditemukan",
			})

			return
		}

		json.NewEncoder(w).Encode(emp)
		return
	}

	rows, err := config.DB.Query(
		"SELECT id, name, position, salary FROM employees",
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var emp models.Employee
		rows.Scan(&emp.ID, &emp.Name, &emp.Position, &emp.Salary)
		employees = append(employees, emp)
	}

	json.NewEncoder(w).Encode(employees)
}

func createEmployee(w http.ResponseWriter, r *http.Request) {
	var payload map[string]interface{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Format JSON tidak valid",
		})
		return
	}

	// ===== VALIDASI REQUIRED =====
	name, ok := payload["name"].(string)
	if !ok || name == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Kesalahan pada field name",
		})
		return
	}

	position, ok := payload["position"].(string)
	if !ok || position == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Kesalahan pada field position",
		})
		return
	}

	// JSON number selalu float64
	salaryFloat, ok := payload["salary"].(float64)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Kesalahan pada field salary",
		})
		return
	}
	salary := int(salaryFloat)

	// ===== INSERT DB =====
	result, err := config.DB.Exec(
		"INSERT INTO employees (name, position, salary) VALUES (?, ?, ?)",
		name, position, salary,
	)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Gagal menyimpan data",
		})
		return
	}

	id, _ := result.LastInsertId()

	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":       id,
		"name":     name,
		"position": position,
		"salary":   salary,
	})
}


func updateEmployee(w http.ResponseWriter, r *http.Request) {
	// ===== VALIDASI ID =====
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "ID tidak valid",
		})
		return
	}

	// ===== PARSE & VALIDASI BODY =====
	var payload map[string]interface{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Format JSON tidak valid",
		})
		return
	}

	name, ok := payload["name"].(string)
	if !ok || name == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Kesalahan pada field name",
		})
		return
	}

	position, ok := payload["position"].(string)
	if !ok || position == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Kesalahan pada field position",
		})
		return
	}

	salaryFloat, ok := payload["salary"].(float64)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Kesalahan pada field salary",
		})
		return
	}
	salary := int(salaryFloat)

	// ===== EXEC UPDATE =====
	result, err := config.DB.Exec(
		"UPDATE employees SET name=?, position=?, salary=? WHERE id=?",
		name, position, salary, id,
	)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Gagal mengupdate data",
		})
		return
	}

	// ===== CEK APAKAH ID ADA =====
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Data tidak ditemukan",
		})
		return
	}

	// ===== RESPONSE SUCCESS =====
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":       id,
		"name":     name,
		"position": position,
		"salary":   salary,
	})
}


func deleteEmployee(w http.ResponseWriter, r *http.Request) {
	// ===== VALIDASI ID =====
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "ID tidak valid",
		})
		return
	}

	// ===== EXEC DELETE =====
	result, err := config.DB.Exec(
		"DELETE FROM employees WHERE id = ?",
		id,
	)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Gagal menghapus data",
		})
		return
	}

	// ===== CEK APAKAH DATA ADA =====
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Data tidak ditemukan",
		})
		return
	}

	// ===== RESPONSE SUCCESS =====
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Data berhasil dihapus",
	})
}

