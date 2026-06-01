# Curator Bot

A Discord bot that fetches news from Miniflux and curates articles using Anthropic's Claude AI based on your preferences.

## Features

- `/ping` - Test if the bot is responding
- `/news` - Get the 5 most recent articles from your Miniflux instance
- `/curate url:<article-url>` - Curate a specific article from any URL

## Environment Variables

The following environment variables are required:

- `DISCORD_TOKEN` - Your Discord bot token
- `MINIFLUX_URL` - URL of your Miniflux instance (e.g., `https://miniflux.example.com`)
- `MINIFLUX_API_KEY` - Your Miniflux API key
- `ANTHROPIC_API_KEY` - Your Anthropic API key

## Setting Up Preferences

Your preferences are embedded directly into the application binary. To customize them:

1. Edit the `src/curator/preferences.txt` file with your interests and preferences
2. Rebuild the application to include your updated preferences

### Example preferences.txt

The file `src/curator/preferences.txt` contains your interests and preferences:

```
I'm a software engineer interested in:

- Go programming language and backend development
- Cloud infrastructure and DevOps tools (Kubernetes, Docker, AWS, etc.)
- AI/ML developments, especially in practical applications
- Open source projects and developer tools
- Startup news and tech industry trends
- Database technologies and distributed systems
- Security best practices and cybersecurity news

I prefer technical deep-dives over surface-level news, and I'm particularly interested in articles that include:
- Code examples or practical implementation details
- Architecture discussions and system design
- Performance optimization techniques
- Real-world case studies and lessons learned
- New tools and frameworks that solve actual problems

I'm less interested in:
- Celebrity tech news or gossip
- Basic tutorials for beginners
- Marketing fluff or product announcements without technical substance
- Political news unless it directly impacts the tech industry
```

No additional environment variable setup is needed - the preferences are compiled into the binary.

## Usage

1. Set up your environment variables
2. Customize your preferences in `src/curator/preferences.txt` (optional)
3. Build the bot: `go build ./cmd/main.go`
4. Run the bot: `./main`
5. Invite the bot to your Discord server with appropriate permissions
6. Use the slash commands in Discord:
   - `/news` - Get recent articles from your feeds
   - `/curate url:https://example.com/article` - Curate any article by URL

## How Curation Works

### URL-based Curation (`/curate url:<article-url>`)
1. **Immediate Response**: The bot responds immediately to acknowledge your request
2. **Background Processing**: Article content is fetched and analyzed in the background
3. **Follow-up Results**: The bot sends a follow-up message with the curation results
4. **Timeout Protection**: If curation takes too long (>2 minutes), a timeout message is sent

The process:
- Fetches the article content from the provided URL
- Uses go-readability to extract clean, readable text from the webpage
- Sends the extracted content to Claude AI along with embedded preferences
- Returns a curation result with score and reasoning

This asynchronous approach ensures the Discord interaction doesn't timeout while allowing for thorough article analysis.

## Benefits of Embedded Preferences

- **Portable**: No external files to manage or deploy
- **Version control**: Preferences are versioned with your code
- **Container-friendly**: Perfect for Docker deployments
- **No configuration drift**: Preferences are locked into the binary
- **Simplified deployment**: Single binary with everything included

## URL-based Curation Benefits

- **Non-blocking**: Get immediate feedback that your request is being processed
- **Reliable**: Built-in timeout protection prevents hanging requests
- **User-friendly**: Clear status updates throughout the process
- **Test any article**: Curate articles from any website
- **Content extraction**: Automatically extracts clean text from web pages
- **Broad compatibility**: Works with most news sites and blogs
- **Simple interface**: Just provide a URL and get instant acknowledgment