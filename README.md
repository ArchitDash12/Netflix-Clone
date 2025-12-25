# 🎬 Netflix Clone

A beautiful Netflix landing page clone built with Go and vanilla HTML/CSS. This project replicates the Netflix homepage design with a responsive layout, email submission form, and trending shows section.

## ✨ Features

- **Authentic Netflix Design**: Replicates the Netflix India homepage with accurate styling
- **Responsive Layout**: Works seamlessly across different screen sizes
- **Email Submission**: Functional email form that processes submissions via POST request
- **Trending Shows Section**: Displays a curated list of trending content
- **Static File Serving**: Efficiently serves CSS, images, and other static assets
- **Go Backend**: Lightweight HTTP server built with Go's standard library

## 🚀 Getting Started

### Prerequisites

- [Go](https://golang.org/dl/) (version 1.16 or higher)
- A modern web browser

### Installation

1. Clone the repository:
```bash
git clone https://github.com/ArchitDash12/Netflix-Clone.git
cd Netflix-Clone
```

2. Run the server:
```bash
go run main.go
```

3. Open your browser and navigate to:
```
http://localhost:8080
```

## 📁 Project Structure

```
Netflix-Clone/
├── main.go                 # Go HTTP server
├── static/
│   ├── index.html         # Main HTML page
│   ├── style.css          # Styling
│   ├── favicon.ico        # Site favicon
│   └── assets/
│       └── images/        # Images (logo, background, show thumbnails)
│           ├── bg.jpg
│           ├── logo.svg
│           ├── list1.jpg
│           ├── list2.jpg
│           ├── list3.jpg
│           ├── list4.jpg
│           └── list5.jpg
└── README.md              # This file
```

## 🎯 How It Works

1. **Server Setup**: The Go server listens on port 8080 and serves static files from the `static/` directory
2. **Route Handling**: 
   - `GET /` or `GET /index`: Serves the main Netflix clone page
   - `POST /`: Handles email form submissions
3. **Static Assets**: All CSS, images, and other assets are served from `/static/` route
4. **Form Submission**: When a user enters their email and clicks "Get Started", the form submits via POST and displays a confirmation page

## 🛠️ Technologies Used

- **Go**: Backend HTTP server
- **HTML5**: Structure and content
- **CSS3**: Styling and layout
- **Vanilla JavaScript**: (No frameworks required)

## 📝 Features in Detail

### Homepage
- Netflix logo and navigation bar
- Hero section with call-to-action
- Email input form with validation
- Language selector and Sign In button
- Trending shows carousel

### Email Submission
- Email validation (HTML5 email input)
- POST request handling
- Confirmation page with submitted email display

## 🔧 Customization

### Changing the Port
Edit `main.go` and modify the port in the `ListenAndServe` function:
```go
http.ListenAndServe(":8080", nil)  // Change 8080 to your desired port
```

### Adding More Shows
Add images to `static/assets/images/` and update the `<ul>` section in `index.html`:
```html
<li><img src="/static/assets/images/your-image.jpg" alt=""></li>
```

## 🤝 Contributing

Contributions are welcome! Feel free to:
- Report bugs
- Suggest new features
- Submit pull requests

## 📄 License

This project is open source and available for educational purposes.

## 👨‍💻 Author

**ArchitDash12**

## 🙏 Acknowledgments

- Netflix for the design inspiration
- Go community for excellent documentation
- All contributors and users of this project

---

⭐ If you like this project, consider giving it a star!

