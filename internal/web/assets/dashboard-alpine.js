(function () {
  "use strict";

  function clipboardState() {
    return {
      copied: "",

      copy(text, success) {
        const value = String(text || "");
        return window.peekCopyText(value, { success: success || "Copied link." }).then((ok) => {
          if (ok) {
            this.copied = value;
            setTimeout(() => { if (this.copied === value) this.copied = ""; }, 1500);
          }
          return ok;
        });
      },

      absoluteURL(value) {
        const text = String(value || "");
        try {
          return new URL(text, window.location.origin).href;
        } catch (e) {
          return text;
        }
      },

      copyAbsolute(value) {
        this.copy(this.absoluteURL(value));
      },
    };
  }

  document.addEventListener("alpine:init", () => {
    Alpine.data("dashboard", () => ({
      ...clipboardState(),
      mode: "file",
      visibility: "restricted",
      fileName: "",
      fileSizeLabel: "",
      html: "",
      name: "",

      setSelectedFile(file) {
        if (!file) {
          this.fileName = "";
          this.fileSizeLabel = "";
          return;
        }
        this.fileName = file.name || "Selected file";
        this.fileSizeLabel = this.formatFileSize(file.size);
      },

      formatFileSize(bytes) {
        const size = Number(bytes);
        if (!Number.isFinite(size) || size < 0) return "";
        if (size < 1024) return `${size} B`;
        if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`;
        return `${(size / (1024 * 1024)).toFixed(1)} MB`;
      },

      canUpload() {
        if (this.mode === "empty") return this.name.trim() !== "";
        if (this.mode === "paste") return this.html.trim().length > 0;
        return this.fileName !== "";
      },

      guardUploadSubmit(event) {
        if (!this.canUpload()) {
          event.preventDefault();
        }
      },

      confirm(event, message) {
        if (!window.confirm(message)) {
          event.preventDefault();
        }
      },
    }));

    Alpine.data("peopleSuggest", () => ({
      kind: "user",
      q: "",
      people: [],
      open: false,
      active: -1,
      _timer: null,
      _abort: null,

      close() {
        this.open = false;
        this.active = -1;
      },

      onInput() {
        clearTimeout(this._timer);
        if (this._abort) this._abort.abort();
        const q = this.q.trim();
        if (this.kind !== "user" || q.length < 2) {
          this.people = [];
          this.close();
          return;
        }
        this._timer = setTimeout(() => this.lookup(q), 200);
      },

      async lookup(q) {
        const ctrl = new AbortController();
        this._abort = ctrl;
        try {
          const res = await fetch("/dashboard/people?q=" + encodeURIComponent(q), {
            credentials: "same-origin",
            headers: { Accept: "application/json" },
            signal: ctrl.signal,
          });
          if (!res.ok) throw new Error("bad status");
          const data = await res.json();
          if (!data || !Array.isArray(data.people)) throw new Error("bad body");
          this.people = data.people
            .filter((p) => p && typeof p.email === "string" && typeof p.name === "string")
            .slice(0, 8);
          this.open = this.people.length > 0;
          this.active = -1;
        } catch (_) {
          this.people = [];
          this.close();
        }
      },

      pick(person) {
        this.q = person.email;
        this.close();
      },

      move(delta) {
        const n = this.people.length;
        if (n === 0) return;
        this.open = true;
        this.active = this.active < 0 ? (delta > 0 ? 0 : n - 1) : (this.active + delta + n) % n;
      },

      onEnter(event) {
        if (this.open && this.active >= 0) {
          event.preventDefault();
          this.pick(this.people[this.active]);
        }
      },

      onEscape(event) {
        if (this.open) {
          event.preventDefault();
          this.close();
        }
      },
    }));

    Alpine.data("admin", (initial = {}) => ({
      ...clipboardState(),
      settingsTab: "auth",
      oauth: {
        google: Boolean(initial.googleOAuth),
        github: Boolean(initial.githubOAuth),
        oidc: Boolean(initial.oidcOAuth),
      },
      storageBackend: initial.storageBackend || "file",

      confirm(event, message) {
        if (!window.confirm(message)) {
          event.preventDefault();
        }
      },
    }));
  });
})();
