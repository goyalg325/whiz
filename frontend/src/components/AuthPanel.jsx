import { useState } from "react";

export function AuthPanel({ onSubmit, busy, error }) {
  const [mode, setMode] = useState("login");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  function submit(event) {
    event.preventDefault();
    const payload = mode === "register" ? { name, email, password } : { email, password };
    onSubmit(mode, payload);
  }

  return (
    <main className="min-h-screen bg-cloud px-4 py-8 text-ink">
      <section className="mx-auto flex min-h-[calc(100vh-4rem)] max-w-6xl items-center">
        <div className="grid w-full grid-cols-1 overflow-hidden rounded-lg border border-line bg-panel shadow-soft md:grid-cols-[1.05fr_0.95fr]">
          <div className="flex min-h-[520px] flex-col justify-between bg-moss p-8 text-white md:p-10">
            <div>
              <div className="text-sm font-semibold uppercase tracking-[0.18em] text-white/70">
                Whiz
              </div>
              <h1 className="mt-8 max-w-xl text-4xl font-semibold leading-tight md:text-5xl">
                Team chat with useful memory.
              </h1>
            </div>
            <div className="h-px w-24 bg-white/25" />
          </div>

          <form onSubmit={submit} className="flex min-h-[520px] flex-col justify-center p-6 md:p-10">
            <div className="mb-8 flex rounded-md border border-line bg-cloud p-1">
              <button
                type="button"
                onClick={() => setMode("login")}
                className={`h-10 flex-1 rounded px-3 text-sm font-medium ${
                  mode === "login" ? "bg-panel text-ink shadow-sm" : "text-ink/60"
                }`}
              >
                Login
              </button>
              <button
                type="button"
                onClick={() => setMode("register")}
                className={`h-10 flex-1 rounded px-3 text-sm font-medium ${
                  mode === "register" ? "bg-panel text-ink shadow-sm" : "text-ink/60"
                }`}
              >
                Register
              </button>
            </div>

            <div className="space-y-4">
              {mode === "register" && (
                <label className="block">
                  <span className="mb-1 block text-sm font-medium text-ink/70">Name</span>
                  <input
                    value={name}
                    onChange={(event) => setName(event.target.value)}
                    className="h-11 w-full rounded-md border border-line bg-white px-3 outline-none focus:border-moss"
                    required
                  />
                </label>
              )}

              <label className="block">
                <span className="mb-1 block text-sm font-medium text-ink/70">Email</span>
                <input
                  type="email"
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                  className="h-11 w-full rounded-md border border-line bg-white px-3 outline-none focus:border-moss"
                  required
                />
              </label>

              <label className="block">
                <span className="mb-1 block text-sm font-medium text-ink/70">Password</span>
                <input
                  type="password"
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  className="h-11 w-full rounded-md border border-line bg-white px-3 outline-none focus:border-moss"
                  minLength={8}
                  required
                />
              </label>
            </div>

            {error && <div className="mt-4 rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">{error}</div>}

            <button
              type="submit"
              disabled={busy}
              className="mt-6 h-11 rounded-md bg-moss px-4 text-sm font-semibold text-white hover:bg-ink disabled:cursor-not-allowed disabled:opacity-60"
            >
              {busy ? "Working..." : mode === "login" ? "Login" : "Create account"}
            </button>
          </form>
        </div>
      </section>
    </main>
  );
}
