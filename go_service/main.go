package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()
	router.HandleFunc("/api/v1/students/{id}/report", HandleStudentReport).Methods("GET")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Student Report microservice running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}

func HandleStudentReport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	studentID := vars["id"]

	apiHost := os.Getenv("BACKEND_URL")
	if apiHost == "" {
		http.Error(w, "BACKEND_URL not set", http.StatusInternalServerError)
		return
	}

	// host from ENV var, endpoint hardcoded
	studentURL := fmt.Sprintf("%s/api/v1/students/%s", apiHost, studentID)

	student, err := fetchStudent(studentURL)
	if err != nil {
		log.Println("Error fetching student:", err)
		http.Error(w, "Failed to fetch student", http.StatusBadGateway)
		return
	}

	// ensure reports folder exists
	_ = os.MkdirAll("reports", 0755)

	filePath := fmt.Sprintf("reports/student_%s.pdf", studentID)

	// GenerateStudentPDF comes from pdf.go (same package)
	err = GenerateStudentPDF(student, filePath)
	if err != nil {
		log.Println("Error generating PDF:", err)
		http.Error(w, "Failed to generate PDF", http.StatusInternalServerError)
		return
	}

	// Send PDF as download
	w.Header().Set("Content-Disposition", "attachment; filename=student_report.pdf")
	w.Header().Set("Content-Type", "application/pdf")

	http.ServeFile(w, r, filePath)
}

func fetchStudent(url string) (Student, error) {
	resp, err := http.Get(url)
	if err != nil {
		return Student{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return Student{}, fmt.Errorf("bad response: %d - %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Student{}, err
	}

	var student Student
	err = json.Unmarshal(body, &student)
	if err != nil {
		return Student{}, err
	}

	return student, nil
}
