package backend

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// ContactFormData holds parsed and validated contact form submission data.
type ContactFormData struct {
	FullName  string
	Email     string
	Phone     string
	Message   string
	Service   string
	Timestamp time.Time
}

// ContactResponse is the JSON response sent back to the client.
type ContactResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// HomeHandler serves the main landing page template.
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles("./templates/index.html")
	if err != nil {
		log.Printf("ERROR: failed to parse template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, nil); err != nil {
		log.Printf("ERROR: failed to execute template: %v", err)
	}
}

// ContactHandler handles form submissions from the contact section.
func ContactHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(ContactResponse{
			Success: false,
			Error:   "Method not allowed. Use POST.",
		})
		return
	}

	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ContactResponse{
			Success: false,
			Error:   "Failed to parse form data.",
		})
		return
	}

	// Extract and sanitize fields
	data := ContactFormData{
		FullName:  strings.TrimSpace(r.FormValue("full_name")),
		Email:     strings.TrimSpace(r.FormValue("email")),
		Phone:     strings.TrimSpace(r.FormValue("phone")),
		Message:   strings.TrimSpace(r.FormValue("message")),
		Service:   strings.TrimSpace(r.FormValue("service")),
		Timestamp: time.Now(),
	}

	// --- Validation ---
	if data.FullName == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ContactResponse{
			Success: false,
			Error:   "Full name is required.",
		})
		return
	}

	if len(data.FullName) < 2 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ContactResponse{
			Success: false,
			Error:   "Please enter your full name.",
		})
		return
	}

	if data.Email == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ContactResponse{
			Success: false,
			Error:   "Email address is required.",
		})
		return
	}

	if !emailRegex.MatchString(data.Email) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ContactResponse{
			Success: false,
			Error:   "Please enter a valid email address.",
		})
		return
	}

	if data.Message == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ContactResponse{
			Success: false,
			Error:   "Please tell us about your project.",
		})
		return
	}

	// --- Simulate processing: log to console ---
	log.Println("─────────────────────────────────────────────")
	log.Println("📬  NEW CONTACT FORM SUBMISSION — AMJ HUB")
	log.Println("─────────────────────────────────────────────")
	log.Printf("  Timestamp : %s", data.Timestamp.Format("2006-01-02 15:04:05"))
	log.Printf("  Full Name : %s", data.FullName)
	log.Printf("  Email     : %s", data.Email)
	log.Printf("  Phone     : %s", ifEmpty(data.Phone, "(not provided)"))
	log.Printf("  Service   : %s", ifEmpty(data.Service, "(not specified)"))
	log.Printf("  Message   : %s", data.Message)
	log.Println("─────────────────────────────────────────────")
	log.Println("✅  Inquiry logged. Ready for CRM/email dispatch.")
	log.Println("─────────────────────────────────────────────")

	// Return success response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ContactResponse{
		Success: true,
		Message: "Thank you, " + data.FullName + "! Your inquiry has been received. Our team will reach out to you at " + data.Email + " within 24 hours.",
	})
}

// ifEmpty returns fallback if s is empty.
func ifEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
