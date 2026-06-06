package bot

import (
	"bytes"
	"fmt"
	"html/template"
	"time"

	"github.com/tsharkey/curator/src/curator"
)

type ReportBuilder struct {
	articles []curator.MinifluxCurationResult
}

type ReportData struct {
	Title       string
	GeneratedAt string
	Articles    []curator.MinifluxCurationResult
	Count       int
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            line-height: 1.6;
            color: #333;
            max-width: 1200px;
            margin: 0 auto;
            padding: 20px;
            background-color: #f8f9fa;
        }
        .header {
            text-align: center;
            margin-bottom: 40px;
            padding: 30px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border-radius: 12px;
            box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
        }
        .header h1 {
            margin: 0 0 10px 0;
            font-size: 2.5em;
            font-weight: 300;
        }
        .header .subtitle {
            font-size: 1.1em;
            opacity: 0.9;
        }
        .stats {
            display: flex;
            justify-content: center;
            gap: 30px;
            margin: 20px 0;
            flex-wrap: wrap;
        }
        .stat {
            text-align: center;
        }
        .stat-number {
            font-size: 2em;
            font-weight: bold;
            color: #fff;
        }
        .stat-label {
            font-size: 0.9em;
            opacity: 0.8;
        }
        .articles {
            display: grid;
            gap: 25px;
            margin-top: 30px;
        }
        .article {
            background: white;
            border-radius: 12px;
            padding: 25px;
            box-shadow: 0 2px 10px rgba(0, 0, 0, 0.08);
            border-left: 4px solid #28a745;
            transition: transform 0.2s ease, box-shadow 0.2s ease;
        }
        .article:hover {
            transform: translateY(-2px);
            box-shadow: 0 4px 20px rgba(0, 0, 0, 0.12);
        }
        .article-title {
            font-size: 1.4em;
            font-weight: 600;
            margin: 0 0 15px 0;
            color: #2c3e50;
        }
        .article-title a {
            color: inherit;
            text-decoration: none;
        }
        .article-title a:hover {
            color: #3498db;
            text-decoration: underline;
        }
        .article-meta {
            display: flex;
            gap: 20px;
            margin-bottom: 20px;
            font-size: 0.9em;
            color: #6c757d;
            flex-wrap: wrap;
        }
        .meta-item {
            display: flex;
            align-items: center;
            gap: 5px;
        }
        .meta-icon {
            font-size: 1.1em;
        }
        .section {
            margin-bottom: 20px;
        }
        .section-title {
            font-weight: 600;
            color: #495057;
            margin-bottom: 8px;
            font-size: 1.05em;
            display: flex;
            align-items: center;
            gap: 8px;
        }
        .section-content {
            color: #6c757d;
            line-height: 1.7;
        }
        .summary {
            background-color: #f8f9fa;
            padding: 15px;
            border-radius: 8px;
            border-left: 3px solid #17a2b8;
        }
        .reasoning {
            background-color: #fff3cd;
            padding: 15px;
            border-radius: 8px;
            border-left: 3px solid #ffc107;
        }
        .footer {
            text-align: center;
            margin-top: 50px;
            padding: 20px;
            color: #6c757d;
            font-size: 0.9em;
        }
        .no-articles {
            text-align: center;
            padding: 60px 20px;
            color: #6c757d;
        }
        .no-articles-icon {
            font-size: 4em;
            margin-bottom: 20px;
            opacity: 0.5;
        }
        @media (max-width: 768px) {
            body {
                padding: 10px;
            }
            .header h1 {
                font-size: 2em;
            }
            .stats {
                gap: 15px;
            }
            .article-meta {
                flex-direction: column;
                gap: 10px;
            }
        }
    </style>
</head>
<body>
    <div class="header">
        <h1>📖 {{.Title}}</h1>
        <div class="subtitle">Generated on {{.GeneratedAt}}</div>
        <div class="stats">
            <div class="stat">
                <div class="stat-number">{{.Count}}</div>
                <div class="stat-label">Recommended Articles</div>
            </div>
        </div>
    </div>

    {{if .Articles}}
    <div class="articles">
        {{range .Articles}}
        <article class="article">
            <h2 class="article-title">
                <a href="{{.Entry.URL}}" target="_blank" rel="noopener noreferrer">
                    {{.Entry.Title}}
                </a>
            </h2>
            
            <div class="article-meta">
                <div class="meta-item">
                    <span class="meta-icon">📰</span>
                    <span>{{.Entry.Feed.Title}}</span>
                </div>
                <div class="meta-item">
                    <span class="meta-icon">📅</span>
                    <span>{{.Entry.Date.Format "Jan 2, 2006"}}</span>
                </div>
            </div>

            <div class="section">
                <div class="section-title">
                    <span>📋</span>
                    Summary
                </div>
                <div class="section-content summary">
                    {{.Summary}}
                </div>
            </div>

            <div class="section">
                <div class="section-title">
                    <span>💡</span>
                    Why Recommended
                </div>
                <div class="section-content reasoning">
                    {{.Reasoning}}
                </div>
            </div>
        </article>
        {{end}}
    </div>
    {{else}}
    <div class="no-articles">
        <div class="no-articles-icon">📭</div>
        <h3>No Articles Recommended</h3>
        <p>No articles met the criteria for recommendation in this curation run.</p>
    </div>
    {{end}}

    <div class="footer">
        <p>🤖 Generated by Curator Auto-Curation System</p>
    </div>
</body>
</html>`

func NewReportBuilder() *ReportBuilder {
	return &ReportBuilder{
		articles: make([]curator.MinifluxCurationResult, 0),
	}
}

func (rb *ReportBuilder) AddArticle(result curator.MinifluxCurationResult) {
	if result.Recommendation == "read" {
		rb.articles = append(rb.articles, result)
	}
}

func (rb *ReportBuilder) HasArticles() bool {
	return len(rb.articles) > 0
}

func (rb *ReportBuilder) GetArticleCount() int {
	return len(rb.articles)
}

func (rb *ReportBuilder) GenerateHTML() (string, error) {
	tmpl, err := template.New("report").Parse(htmlTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML template: %w", err)
	}

	data := ReportData{
		Title:       "Daily Curation Report",
		GeneratedAt: time.Now().Format("Monday, January 2, 2006 at 3:04 PM"),
		Articles:    rb.articles,
		Count:       len(rb.articles),
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute HTML template: %w", err)
	}

	return buf.String(), nil
}

func (rb *ReportBuilder) Reset() {
	rb.articles = rb.articles[:0]
}
