package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /landing/home", landingHome)
	// mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
	// 	w.Header().Set("Content-Type", "application/json")
	// 	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	// })

	mux.HandleFunc("GET /api/health", getHealth)

	mux.HandleFunc("POST /api/youtube/info", postYTInfo)
	mux.HandleFunc("POST /api/youtube/formats", postYTFormats)
	mux.HandleFunc("POST /api/youtube/download", postYTDownload)

	mux.HandleFunc("POST /api/convert", postConvert)

	mux.HandleFunc("GET /api/jobs", getJobs)
	mux.HandleFunc("GET /api/jobs/{id}", getJobsById)
	mux.HandleFunc("DELETE /api/jobs/{id}", deleteJobsById)

	mux.HandleFunc("GET /api/jobs/{id}/download", getJobsByIdDownload)
	mux.HandleFunc("DELETE /api/jobs/{id}/files", deleteJobsByIdFiles)

	log.Println("Server is running on port 8000")

	err := http.ListenAndServe(":8000", mux)
	if err != nil {
		log.Fatal(err)
	}
}

func landingHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func getHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func postYTInfo(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Youtube Info")
}

func postYTFormats(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Youtube Formats")
}

func postYTDownload(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Youtube Download")
}

func postConvert(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Convert")
}

func getJobs(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Jobs")
}

func getJobsById(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Get Jobs by Id")
}

func deleteJobsById(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Delete Jobs by Id")
}

func getJobsByIdDownload(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Download Complete!")
}

func deleteJobsByIdFiles(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Delete generated files")
}
