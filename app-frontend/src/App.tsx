import './index.css';

function App() {
  return (
    <main className="app-shell">
      <header className="app-hero">
        <p className="eyebrow">Portal</p>
        <h1>APAD Portal</h1>
        <p className="lede">
          React + TypeScript starter. Begin wiring your portal UI here.
        </p>
      </header>
      <section className="card-grid">
        <article className="card">
          <h2>Ready to build</h2>
          <p>
            Update this layout with your routes, components, and data fetching. Vite dev server is configured for fast iteration.
          </p>
        </article>
        <article className="card">
          <h2>Where to start</h2>
          <ul>
            <li>Edit <code>src/App.tsx</code> and <code>src/index.css</code></li>
            <li>Add pages/components under <code>src/</code></li>
            <li>Update API base URLs and env vars as needed</li>
          </ul>
        </article>
      </section>
    </main>
  );
}

export default App;
