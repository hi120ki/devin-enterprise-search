package server

const indexTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Devin Enterprise Search</title>
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bulma@1.0.4/css/bulma.min.css">
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Work+Sans:wght@300;400;600;700&family=JetBrains+Mono:wght@400;600&display=swap" rel="stylesheet">
    <style>
        :root {
            --bg-primary: #0a0e27;
            --bg-secondary: #151b3d;
            --bg-tertiary: #1f2847;
            --text-primary: #e8eaf6;
            --text-secondary: #9fa8da;
            --accent-coral: #ff6b6b;
            --accent-purple: #7c4dff;
            --accent-cyan: #18b6ff;
        }

        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: 'Work Sans', sans-serif;
            background: var(--bg-primary);
            color: var(--text-primary);
            min-height: 100vh;
            position: relative;
            overflow-x: hidden;
        }

        body::before {
            content: '';
            position: fixed;
            top: 0;
            left: 0;
            right: 0;
            bottom: 0;
            background:
                radial-gradient(circle at 20% 20%, rgba(124, 77, 255, 0.1) 0%, transparent 50%),
                radial-gradient(circle at 80% 80%, rgba(255, 107, 107, 0.1) 0%, transparent 50%),
                radial-gradient(circle at 40% 60%, rgba(24, 255, 255, 0.05) 0%, transparent 50%);
            pointer-events: none;
            z-index: 0;
        }

        body::after {
            content: '';
            position: fixed;
            top: 0;
            left: 0;
            right: 0;
            bottom: 0;
            background-image: url("data:image/svg+xml,%3Csvg viewBox='0 0 400 400' xmlns='http://www.w3.org/2000/svg'%3E%3Cfilter id='noiseFilter'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='2.5' numOctaves='3' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23noiseFilter)' opacity='0.03'/%3E%3C/svg%3E");
            pointer-events: none;
            z-index: 1;
        }

        .container-custom {
            position: relative;
            z-index: 2;
            max-width: 1200px;
            margin: 0 auto;
            padding: 3rem 2rem;
            animation: fadeInUp 0.8s ease-out;
        }

        @keyframes fadeInUp {
            from {
                opacity: 0;
                transform: translateY(20px);
            }
            to {
                opacity: 1;
                transform: translateY(0);
            }
        }

        .header {
            margin-bottom: 4rem;
            animation: fadeInUp 0.8s ease-out 0.1s both;
        }

        .title-main {
            font-size: clamp(2.5rem, 6vw, 4.5rem);
            font-weight: 700;
            line-height: 1.1;
            margin-bottom: 1rem;
            background: linear-gradient(135deg, var(--text-primary) 0%, var(--accent-cyan) 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            background-clip: text;
            letter-spacing: -0.02em;
        }

        .subtitle-main {
            font-size: 1.25rem;
            color: var(--text-secondary);
            font-weight: 300;
            letter-spacing: 0.02em;
        }

        .search-section {
            background: var(--bg-secondary);
            border-radius: 24px;
            padding: 3rem;
            margin-bottom: 3rem;
            border: 1px solid rgba(124, 77, 255, 0.2);
            box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
            animation: fadeInUp 0.8s ease-out 0.2s both;
            position: relative;
        }

        .search-section::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            right: 0;
            height: 3px;
            background: linear-gradient(90deg, var(--accent-purple), var(--accent-coral), var(--accent-cyan));
            border-radius: 24px 24px 0 0;
        }

        .field-custom {
            margin-bottom: 1.5rem;
        }

        .label-custom {
            font-size: 0.875rem;
            font-weight: 600;
            color: var(--text-secondary);
            text-transform: uppercase;
            letter-spacing: 0.1em;
            margin-bottom: 0.75rem;
            display: block;
        }

        .input-custom {
            width: 100%;
            padding: 1.25rem 1.5rem;
            font-size: 1.125rem;
            font-family: 'Work Sans', sans-serif;
            background: var(--bg-tertiary);
            border: 2px solid transparent;
            border-radius: 16px;
            color: var(--text-primary);
            transition: all 0.3s ease;
        }

        .input-custom:focus {
            outline: none;
            border-color: var(--accent-purple);
            background: var(--bg-primary);
            box-shadow: 0 0 0 4px rgba(124, 77, 255, 0.1);
        }

        .input-custom::placeholder {
            color: var(--text-secondary);
            opacity: 0.5;
        }

        .button-custom {
            padding: 1.25rem 3rem;
            font-size: 1.125rem;
            font-weight: 600;
            background: linear-gradient(135deg, var(--accent-purple), var(--accent-coral));
            border: none;
            border-radius: 16px;
            color: white;
            cursor: pointer;
            transition: all 0.3s ease;
            text-transform: uppercase;
            letter-spacing: 0.05em;
            box-shadow: 0 10px 30px rgba(124, 77, 255, 0.3);
        }

        .button-custom:hover {
            transform: translateY(-2px);
            box-shadow: 0 15px 40px rgba(124, 77, 255, 0.4);
        }

        .button-custom:active {
            transform: translateY(0);
        }

        .error-message {
            background: rgba(255, 107, 107, 0.1);
            border-left: 4px solid var(--accent-coral);
            padding: 1.5rem;
            border-radius: 12px;
            margin-top: 2rem;
            color: var(--accent-coral);
            font-weight: 500;
        }

        .results-section {
            animation: fadeInUp 0.8s ease-out 0.3s both;
        }

        .result-card {
            background: var(--bg-secondary);
            border-radius: 20px;
            padding: 2.5rem;
            margin-bottom: 2rem;
            border: 1px solid rgba(124, 77, 255, 0.15);
            box-shadow: 0 10px 40px rgba(0, 0, 0, 0.2);
        }

        .meta-details {
            margin-bottom: 2rem;
            padding-bottom: 1.5rem;
            border-bottom: 1px solid rgba(159, 168, 218, 0.1);
        }

        .meta-details summary {
            cursor: pointer;
            font-size: 0.875rem;
            font-weight: 600;
            color: var(--text-secondary);
            text-transform: uppercase;
            letter-spacing: 0.05em;
            padding: 0.75rem 0;
            user-select: none;
            list-style: none;
        }

        .meta-details summary::-webkit-details-marker {
            display: none;
        }

        .meta-details summary::before {
            content: '▶';
            display: inline-block;
            margin-right: 0.5rem;
            transition: transform 0.3s ease;
            color: var(--accent-purple);
        }

        .meta-details[open] summary::before {
            transform: rotate(90deg);
        }

        .meta-details summary:hover {
            color: var(--text-primary);
        }

        .meta-label {
            font-size: 0.75rem;
            font-weight: 600;
            color: var(--text-secondary);
            text-transform: uppercase;
            letter-spacing: 0.1em;
            margin-bottom: 0.5rem;
            margin-top: 1rem;
        }

        .meta-value {
            font-size: 1rem;
            color: var(--text-primary);
            font-family: 'JetBrains Mono', monospace;
            background: var(--bg-tertiary);
            padding: 0.75rem 1rem;
            border-radius: 8px;
            margin-top: 0.5rem;
        }

        .answer-section {
            font-size: 1.125rem;
            line-height: 1.8;
            color: var(--text-primary);
        }

        .answer-section h1,
        .answer-section h2,
        .answer-section h3 {
            margin-top: 2rem;
            margin-bottom: 1rem;
            color: var(--accent-cyan);
            font-weight: 600;
        }

        .answer-section h1 {
            font-size: 2rem;
        }

        .answer-section h2 {
            font-size: 1.75rem;
        }

        .answer-section h3 {
            font-size: 1.5rem;
        }

        .answer-section p {
            margin-bottom: 1.25rem;
        }

        .answer-section strong {
            color: var(--text-primary);
            font-weight: 600;
        }

        .answer-section ul,
        .answer-section ol {
            margin-left: 1.5rem;
            margin-bottom: 1.25rem;
        }

        .answer-section li {
            margin-bottom: 0.5rem;
        }

        .answer-section code {
            font-family: 'JetBrains Mono', monospace;
            background: var(--bg-tertiary);
            padding: 0.25rem 0.5rem;
            border-radius: 4px;
            font-size: 0.9em;
            color: var(--accent-cyan);
        }

        .answer-section pre {
            background: var(--bg-tertiary);
            padding: 1.5rem;
            border-radius: 12px;
            overflow-x: auto;
            margin-bottom: 1.25rem;
        }

        .answer-section pre code {
            background: none;
            padding: 0;
        }

        .answer-section a {
            color: var(--accent-coral);
            text-decoration: none;
            border-bottom: 1px solid transparent;
            transition: border-color 0.3s ease;
        }

        .answer-section a:hover {
            border-bottom-color: var(--accent-coral);
        }

        .answer-section blockquote {
            border-left: 4px solid var(--accent-purple);
            padding-left: 1.5rem;
            margin: 1.5rem 0;
            color: var(--text-secondary);
            font-style: italic;
        }

        @media (max-width: 768px) {
            .container-custom {
                padding: 2rem 1rem;
            }

            .title-main {
                font-size: 2rem;
            }

            .search-section {
                padding: 2rem;
            }

            .result-card {
                padding: 1.5rem;
            }

            .button-custom {
                width: 100%;
                padding: 1rem;
            }
        }
    </style>
</head>
<body>
    <div class="container-custom">
        <div class="header">
            <h1 class="title-main">Devin Enterprise Search</h1>
            <p class="subtitle-main">Semantic search across thousands of repositories</p>
        </div>

        <div class="search-section">
            <form method="POST" action="/">
                <div class="field-custom">
                    <label class="label-custom" for="query">Search Query</label>
                    <input
                        type="text"
                        name="query"
                        id="query"
                        class="input-custom"
                        placeholder="e.g., How to implement authentication in Go?"
                        value="{{.Query}}"
                        required
                        autofocus
                    >
                </div>
                <button type="submit" class="button-custom">Search</button>
            </form>

            {{if .Error}}
            <div class="error-message">
                {{.Error}}
            </div>
            {{end}}
        </div>

        {{if .HasResult}}
        <div class="results-section">
            <div class="result-card">
                <details class="meta-details">
                    <summary>Query Details</summary>
                    <div class="meta-label">Original Query</div>
                    <div class="meta-value">{{.Query}}</div>
                    {{if .VectorQuery}}
                    <div class="meta-label">Vector Search Query</div>
                    <div class="meta-value">{{.VectorQuery}}</div>
                    {{end}}
                    {{if .SearchedRepos}}
                    <div class="meta-label">Searched Repositories</div>
                    <div class="meta-value">
                        {{range $index, $repo := .SearchedRepos}}
                            {{if $index}}, {{end}}{{$repo}}
                        {{end}}
                    </div>
                    {{end}}
                </details>

                <div class="answer-section">
                    {{.AnswerHTML}}
                </div>
            </div>
        </div>
        {{end}}
    </div>

    <script>
        // Open external links in new tab
        document.addEventListener('DOMContentLoaded', function() {
            const answerSection = document.querySelector('.answer-section');
            if (answerSection) {
                const links = answerSection.querySelectorAll('a');
                links.forEach(link => {
                    const href = link.getAttribute('href');
                    // Open external links (including DeepWiki) in new tab
                    if (href && (href.startsWith('http://') || href.startsWith('https://'))) {
                        link.setAttribute('target', '_blank');
                        link.setAttribute('rel', 'noopener noreferrer');
                    }
                });
            }
        });
    </script>
</body>
</html>
`
