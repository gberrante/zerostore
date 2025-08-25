package s3

import (
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
)

func RespondWithXML(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(statusCode)
	err := xml.NewEncoder(w).Encode(data)
	if err != nil {
		log.Printf("Error encoding XML response: %s", err)
		http.Error(w, "Failed to encode XML", http.StatusInternalServerError)
	}
}

func RespondWithErrorXML(w http.ResponseWriter, bucket, key, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(statusCode)
	response := ErrorResponse{
		XMLName:   struct{}{},
		Code:      "Server Error",
		Message:   message,
		Resource:  fmt.Sprintf("/%s/%s", bucket, key),
		RequestID: "no-request-id",
	}
	err := xml.NewEncoder(w).Encode(response)
	if err != nil {
		log.Printf("Error encoding XML error response: %s", err)
		http.Error(w, "Failed to encode XML error response", http.StatusInternalServerError)
	}
}

type ErrorResponse struct {
	XMLName   struct{} `xml:"Error"`
	Code      string   `xml:"Code"`
	Message   string   `xml:"Message"`
	Resource  string   `xml:"Resource"`
	RequestID string   `xml:"RequestId"`
}
