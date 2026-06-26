# AMJ HUB — Professional Cinematography & Visual Production Website

A complete, production-ready Go web application for AMJ HUB, a professional
cinematography, photography, videography, and drone services brand.

---

## Tech Stack

| Layer    | Technology                                     |
|----------|------------------------------------------------|
| Backend  | Go (Golang) · `net/http` standard library      |
| Frontend | HTML5 · CSS3 (Variables, Grid, Flexbox)        |
| Fonts    | Google Fonts — Playfair Display + Inter        |
| No deps  | Zero external Go packages required             |

---

## Project Structure

```
amjhub/
├── main.go                   # Server entry point & router
├── go.mod                    # Go module definition
├── backend/
│   └── handlers.go           # Route handlers (home page, contact form)
├── static/
│   ├── css/
│   │   └── style.css         # Full design system (variables, components)
│   └── js/
│       └── main.js           # Nav, animations, AJAX form submission
└── templates/
    └── index.html            # Main landing page template
```

---

## Getting Started

### Prerequisites
- Go 1.21+ installed ([https://go.dev/dl/](https://go.dev/dl/))

### Run Locally

```bash
# Clone / navigate to project
cd amjhub

# Run the server
go run main.go
```

Open your browser at: **http://localhost:8080**

### Build for Production

```bash
# Build binary
go build -o amjhub-server .

# Run binary
./amjhub-server
```

---

## Features

### Frontend
- ✅ Sticky, scroll-aware navigation bar with mobile hamburger menu
- ✅ Cinematic hero section with letterbox overlay, ambient grid, animated headline
- ✅ About section with company story and value proposition
- ✅ Services grid — 3 core services + 8 additional service tiles
- ✅ "Why Choose Us" section with feature highlights
- ✅ Full contact & inquiry form with inline AJAX response (no page reload)
- ✅ Responsive footer with links and company info
- ✅ Scroll-reveal animations using IntersectionObserver
- ✅ Animated stat counters
- ✅ CSS custom properties for easy theme editing
- ✅ Fully responsive down to 320px
- ✅ `prefers-reduced-motion` respected

### Backend (Go)
- ✅ Serves HTML template via `html/template`
- ✅ Serves all static assets (CSS/JS) from `/static/`
- ✅ `POST /contact` endpoint:
  - Parses `application/x-www-form-urlencoded` form data
  - Validates: full name (required, ≥2 chars) + email (required, regex) + message (required)
  - Logs structured inquiry to terminal
  - Returns JSON `{ success: true/false, message/error }` for AJAX handling
- ✅ Health check endpoint at `GET /health`
- ✅ 404 handling

---

## Customising the Theme

All design tokens live in `static/css/style.css` at the top under `:root {}`:

```css
:root {
  --color-gold:    #C9A84C;   /* ← Change brand accent color here */
  --color-black:   #0A0A0A;   /* ← Background */
  --font-display:  'Playfair Display', serif;
  --font-body:     'Inter', sans-serif;
  /* ... */
}
```

---

## Production Checklist

- [ ] Replace placeholder phone / email in `templates/index.html`
- [ ] Replace `info@amjhub.com` handler with real email dispatch (SMTP / SendGrid)
- [ ] Add real social media URLs in the contact section
- [ ] Add real portfolio images to `/static/images/`
- [ ] Set `PORT` via environment variable (update `main.go`)
- [ ] Enable HTTPS (via reverse proxy like Nginx or Caddy)
- [ ] Add CSRF protection for the contact form
- [ ] Add rate limiting to `POST /contact`

---

## License

© AMJ HUB. All rights reserved.
