package handler

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"os"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	// 1. Define sources
	reportURL := "https://mausam.imd.gov.in/bengaluru/mcdata/bngdistrict.pdf"
	webhookURL := os.Getenv("DISCORD_WEBHOOK_URL")

	// 2. Fetch the PDF from IMD
	resp, err := http.Get(reportURL)
	if err != nil {
		http.Error(w, "Download failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// 3. Create the multipart payload
	payload := &bytes.Buffer{}
	writer := multipart.NewWriter(payload)
	
	part, err := writer.CreateFormFile("file", "bngdistrict.pdf")
	if err != nil {
		http.Error(w, "Form creation failed", http.StatusInternalServerError)
		return
	}
	
	_, err = io.Copy(part, resp.Body)
	if err != nil {
		http.Error(w, "Data copy failed", http.StatusInternalServerError)
		return
	}
	writer.Close()

	// 4. Post to Discord
	req, _ := http.NewRequest("POST", webhookURL, payload)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	discordResp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Discord request failed", http.StatusBadGateway)
		return
	}
	defer discordResp.Body.Close()

	// 5. Final Response
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Job complete: Report sent to Discord."))
}
