package main

import (
	"log"
	"net/http"
	"os"
)

const demoPage = `<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Dev Edge Demo</title>
    <style>
      :root {
        color-scheme: light;
        font-family: "Iosevka", "JetBrains Mono", monospace;
        background: #f4efe7;
        color: #1f2933;
      }

      body {
        margin: 0;
        min-height: 100vh;
        display: grid;
        place-items: center;
        background:
          radial-gradient(circle at top right, #ffd6a5 0%, transparent 30%),
          radial-gradient(circle at bottom left, #b8f2e6 0%, transparent 35%),
          #f4efe7;
      }

      main {
        width: min(720px, calc(100vw - 32px));
        border: 2px solid #1f2933;
        background: rgba(255, 255, 255, 0.78);
        box-shadow: 12px 12px 0 #1f2933;
        padding: 24px;
      }

      h1 {
        margin-top: 0;
        font-size: clamp(2rem, 4vw, 3.4rem);
        line-height: 1;
      }

      p {
        font-size: 1rem;
        line-height: 1.6;
      }

      button {
        border: 2px solid #1f2933;
        background: #f7b267;
        color: #1f2933;
        font: inherit;
        padding: 12px 16px;
        cursor: pointer;
      }

      .actions {
        display: flex;
        gap: 12px;
        flex-wrap: wrap;
        margin-bottom: 16px;
      }

      pre {
        overflow: auto;
        border: 2px solid #1f2933;
        background: #1f2933;
        color: #f8fafc;
        padding: 16px;
      }

      section + section {
        margin-top: 24px;
      }
    </style>
  </head>
  <body>
    <main>
      <h1>Dev Edge</h1>
      <p>
        This page is served by <code>demo-web</code>, but the browser talks to
        <code>/api/*</code> and <code>/auth/*</code> through the gateway on the
        same origin.
      </p>

      <section>
        <h2>API Demo</h2>
        <div class="actions">
          <button id="load-message" type="button">Load Same-Origin API</button>
        </div>
        <pre id="api-output">Click the button to fetch /api/message?via=dev-edge</pre>
      </section>

      <section>
        <h2>Auth Demo</h2>
        <div class="actions">
          <button id="login" type="button">Login</button>
          <button id="load-session" type="button">Check Session</button>
          <button id="logout" type="button">Logout</button>
        </div>
        <pre id="auth-output">Use the buttons to test cookie-based auth through /auth/*</pre>
      </section>
    </main>
    <script>
      const messageButton = document.getElementById("load-message");
      const loginButton = document.getElementById("login");
      const sessionButton = document.getElementById("load-session");
      const logoutButton = document.getElementById("logout");
      const apiOutput = document.getElementById("api-output");
      const authOutput = document.getElementById("auth-output");

      async function requestJSON(url, options = {}) {
        const response = await fetch(url, {
          credentials: "same-origin",
          ...options,
        });

        const body = await response.json();
        return {
          status: response.status,
          body,
        };
      }

      async function loadMessage() {
        apiOutput.textContent = "Loading...";

        try {
          const data = await requestJSON("/api/message?via=dev-edge");
          apiOutput.textContent = JSON.stringify(data, null, 2);
        } catch (error) {
          apiOutput.textContent = String(error);
        }
      }

      async function loadSession() {
        authOutput.textContent = "Checking session...";

        try {
          const data = await requestJSON("/auth/me");
          authOutput.textContent = JSON.stringify(data, null, 2);
        } catch (error) {
          authOutput.textContent = String(error);
        }
      }

      async function login() {
        authOutput.textContent = "Logging in...";

        try {
          const data = await requestJSON("/auth/login", {
            method: "POST",
          });
          authOutput.textContent = JSON.stringify(data, null, 2);
        } catch (error) {
          authOutput.textContent = String(error);
        }
      }

      async function logout() {
        authOutput.textContent = "Logging out...";

        try {
          const data = await requestJSON("/auth/logout", {
            method: "POST",
          });
          authOutput.textContent = JSON.stringify(data, null, 2);
        } catch (error) {
          authOutput.textContent = String(error);
        }
      }

      messageButton.addEventListener("click", loadMessage);
      loginButton.addEventListener("click", login);
      sessionButton.addEventListener("click", loadSession);
      logoutButton.addEventListener("click", logout);
      loadMessage();
      loadSession();
    </script>
  </body>
</html>
`

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		logger.Printf("INFO demo-web request method=%s path=%s", r.Method, r.URL.Path)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write([]byte(demoPage)); err != nil {
			logger.Printf("ERROR demo-web write failed error=%v", err)
		}
	})

	logger.Printf("INFO demo-web listening addr=:3000")
	if err := http.ListenAndServe(":3000", mux); err != nil {
		logger.Printf("ERROR demo-web stopped error=%v", err)
		os.Exit(1)
	}
}
