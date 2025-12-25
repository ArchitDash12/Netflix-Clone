package main

import (
	"fmt"
	"log"
	"net/http"
)

func index(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		http.ServeFile(w, r, "static/index.html")
		return
	}

	if r.Method == "POST" {
		if err := r.ParseForm(); err != nil {
			fmt.Fprintf(w, "Parseform() err = %s\n", err)
			return
		}

		email := r.FormValue("email")

		// Return a white page with the response
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>Email Submitted</title>
	<style>
		body {
			margin: 0;
			padding: 0;
			background-color: white;
			font-family: Arial, sans-serif;
			display: flex;
			justify-content: center;
			align-items: center;
			min-height: 100vh;
		}
		.container {
			text-align: center;
			padding: 40px;
		}
		h1 {
			color: #333;
			font-size: 32px;
			margin-bottom: 20px;
		}
		p {
			color: #666;
			font-size: 18px;
		}
		.email {
			color: #e50914;
			font-weight: bold;
			font-size: 20px;
			margin-top: 10px;
		}
	</style>
</head>
<body>
	<div class="container">
		<h1>Your email has been entered!</h1>
		<p>Your email id = <span class="email">%s</span></p>
	</div>
</body>
</html>`, email)
		return
	}
}

func main() {
	// Serve static files (CSS, images, etc.)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Serve index page at root
	http.HandleFunc("/", index)
	// Also serve at /index for compatibility
	http.HandleFunc("/index", index)

	fmt.Println("Server starting at port = 8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server Could Not Start")
	}
}
