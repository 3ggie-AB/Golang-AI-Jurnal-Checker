

const video = document.getElementById("bg-video");
video.playbackRate = 0.5;

window.addEventListener("DOMContentLoaded", () => {
    new UploadModal("#upload");
});

class UploadModal {
    constructor(el) {
        this.el = document.querySelector(el);
        this.fileInput = this.el.querySelector("#file");
        this.selectedFile = null;
        this.fileURL = null;
        this.backendMessage = "";
        this.state = 0;

        // cache contents
        this.contents = this.el.querySelectorAll(".modal__content");

        this.el.addEventListener("click", this.action.bind(this));
        this.fileInput.addEventListener("change", this.fileHandle.bind(this));
    }

    action(e) {
        const action = e.target.closest("[data-action]")?.dataset.action;
        if (action && typeof this[action] === "function") {
            this[action]();
        }
    }

    file() {
        this.fileInput.click();
    }

    fileHandle(e) {
        const file = e.target.files[0];
        if (!file) return;

        this.selectedFile = file;
        this.el.querySelector("[data-file]").textContent = file.name;
        this.el.setAttribute("data-ready", "true");
    }

    fileReset() {
        this.fileInput.value = "";
        this.selectedFile = null;
        this.el.setAttribute("data-ready", "false");
    }

    cancel() {
        this.reset();
    }

    reset() {
        this.state = 0;
        this.backendMessage = "";
        this.updateState();
        this.updateProgress(0);
        this.fileReset();
    }

    upload() {
        if (!this.selectedFile) return;

        this.state = 1; // uploading
        this.updateState();
        this.uploadToAPI();
    }

    uploadToAPI() {
        const formData = new FormData();
        formData.append("file", this.selectedFile);

        fetch("/api/check-journal", {
            method: "POST",
            body: formData
        })
            .then(res => res.json())
            .then(res => {
                if (!res.success) {
                    this.backendMessage = res.message || "Upload gagal";
                    this.state = 2;
                    this.updateState();
                    this.updateMessage();
                    return;
                }

                // 🔥 masuk mode processing
                this.state = 1;
                this.updateState();
                this.clearHistory();
                this.connectWebSocket(res.job_id);
            })
            .catch(() => {
                this.backendMessage = "Gagal terhubung ke server";
                this.state = 2;
                this.updateState();
                this.updateMessage();
            });
    }

    connectWebSocket(jobID) {
        const protocol = location.protocol === "https:" ? "wss" : "ws";
        const ws = new WebSocket(`${protocol}://${location.host}/ws/${jobID}`);

        this.appendHistory("info", "Mencoba Upload File ke Server...");

        ws.onmessage = (e) => {
            let data;
            try {
                data = JSON.parse(e.data);
            } catch {
                return;
            }

            if (data.progress !== undefined) {
                this.updateProgress(data.progress);
            }

            if (data.message) {
                this.backendMessage = data.message;
                this.updateMessage();
                this.appendHistory("info", data.message);
            }

            if (data.status === "success") {
                this.state = 3;
                this.backendMessage = data.message;
                this.updateMessage();
                this.updateState();
                ws.close();
            }

            if (data.status === "failed") {
                this.state = 2;
                this.backendMessage = data.message;
                this.updateMessage();
                this.updateState();
                ws.close();
            }
        };

        ws.onerror = () => {
            this.backendMessage = "Terjadi error, koneksi realtime gagal";
            this.state = 2;
            this.updateState();
            this.updateMessage();
            this.appendHistory("failed", "WebSocket error");
        };
    }

    appendHistory(type, text) {
        const history = document.getElementById("history");
        if (!history) return;

        // Convert simple markdown ke HTML
        let htmlText = text
            .replace(/\*\*(.*?)\*\*/g, '<b>$1</b>')   // bold
            .replace(/-(.*)/g, '• $1')                 // list item
            .replace(/\n/g, '<br>');                   // line break

        const div = document.createElement("div");
        div.className = `item ${type}`;
        div.innerHTML = `${htmlText}`;      // pake innerHTML biar bold & bullet muncul

        history.appendChild(div);
        history.scrollTop = history.scrollHeight;
    }

    updateMessage() {
        const content = this.contents[this.state];
        if (!content) return;

        const msgEl = content.querySelector("[data-message]");
        if (msgEl) {
            // Convert simple markdown ke HTML
            let html = this.backendMessage
                .replace(/\*\*(.*?)\*\*/g, '<b>$1</b>')    // bold
                .replace(/-(.*)/g, '• $1')                  // list
                .replace(/\n/g, '<br>');                    // line break

            msgEl.innerHTML = html;
        }
    }

    updateProgress(percent) {

        this.el.querySelector("[data-progress-value]").textContent =
            percent + "%";

        this.el.querySelector("[data-progress-fill]").style.width =
            percent + "%";
    }

    updateState() {
        this.el.setAttribute("data-state", this.state);
    }

    
    clearHistory() {
        const historyEl = document.getElementById('history');
        historyEl.innerHTML = '';
    }

    async copy() {
        if (!this.fileURL) return;
        await navigator.clipboard.writeText(this.fileURL);
    }
}
const btn = document.getElementById("offCanvasBtn");
const offcanvas = document.getElementById("offcanvas");
const closeBtn = document.getElementById("offCanvasClose");
const overlay = document.getElementById("offcanvasOverlay");

btn.addEventListener("click", () => {
    offcanvas.classList.add("open");
    closeBtn.classList.add("show")
    overlay.classList.add("show");
});

[closeBtn, overlay].forEach(el => {
    el.addEventListener("click", () => {
        offcanvas.classList.remove("open");
        closeBtn.classList.remove("show")
        overlay.classList.remove("show");
    });
});