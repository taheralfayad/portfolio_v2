package v1

import (
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type blogPreviewMetadata struct {
	Title     string `json:"title"`
	Clickbait string `json:"clickbait"`
}

type blogPreviewData struct {
	Title       string
	Description string
	URL         string
}

var blogPreviewTemplate = template.Must(template.New("blog-preview").Parse(`<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<title>{{.Title}}</title>
	<meta name="description" content="{{.Description}}">
	<link rel="canonical" href="{{.URL}}">
	<meta property="og:type" content="article">
	<meta property="og:title" content="{{.Title}}">
	<meta property="og:description" content="{{.Description}}">
	<meta property="og:url" content="{{.URL}}">
	<meta name="twitter:card" content="summary">
	<meta name="twitter:title" content="{{.Title}}">
	<meta name="twitter:description" content="{{.Description}}">
</head>
<body>
	<p><a href="{{.URL}}">{{.Title}}</a></p>
</body>
</html>
`))

func siteURL(c *gin.Context) string {
	if site := strings.TrimRight(os.Getenv("SITE_URL"), "/"); site != "" {
		return site
	}

	scheme := "http"
	if c.GetHeader("X-Forwarded-Proto") == "https" || c.Request.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host
}

func GetBlogPreview(c *gin.Context, db *sql.DB) {
	blogID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Data(http.StatusNotFound, "text/html; charset=utf-8", []byte("<!doctype html><html><head><title>Post not found</title></head><body><p>Post not found.</p></body></html>"))
		return
	}

	var metadata string

	query := `
		SELECT metadata
		FROM blog
		WHERE id = $1
	`

	err = db.QueryRow(query, blogID).Scan(&metadata)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.Data(http.StatusNotFound, "text/html; charset=utf-8", []byte("<!doctype html><html><head><title>Post not found</title></head><body><p>Post not found.</p></body></html>"))
			return
		}
		slog.Error("error while retrieving blog preview", err)
		c.Data(http.StatusInternalServerError, "text/html; charset=utf-8", []byte("<!doctype html><html><head><title>Error</title></head><body><p>Something went wrong.</p></body></html>"))
		return
	}

	var meta blogPreviewMetadata
	if err := json.Unmarshal([]byte(metadata), &meta); err != nil {
		slog.Error("error while parsing blog metadata", err)
	}

	title := strings.TrimSpace(meta.Title)
	if title == "" {
		title = "Blog Post"
	}

	data := blogPreviewData{
		Title:       title,
		Description: strings.TrimSpace(meta.Clickbait),
		URL:         siteURL(c) + "/blog/" + strconv.Itoa(blogID),
	}

	c.Header("Cache-Control", "public, max-age=300")
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(http.StatusOK)
	if err := blogPreviewTemplate.Execute(c.Writer, data); err != nil {
		slog.Error("error while rendering blog preview", err)
	}
}
