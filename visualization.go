package main

import (
	"fmt"
	"os"

	"timeline-token/db"
)

// GenerateVisualization writes the unified aggregated dashboard HTML (semantic_map.html)
// powered by /api/overview, /api/timeline, /api/relations, /api/youtube, and /api/graph.
func GenerateVisualization() {
	fmt.Println("Generating Aggregated Timeline + GLiNER2 + YouTube Dashboard (semantic_map.html)...")

	htmlContent := `<!DOCTYPE html>
<html lang="es">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Timeline Token × Radar Democracia</title>
    <style>
        :root {
            --bg: #0f1115;
            --panel: #171a21;
            --card: #1d212b;
            --card-hover: #242936;
            --border: #2c3342;
            --text: #e6e9ef;
            --muted: #98a2b3;
            --accent: #38bdf8;
            --teal: #2dd4bf;
            --gold: #facc15;
            --red: #f87171;
            --orange: #fb923c;
            --purple: #a78bfa;
            --green: #4ade80;
        }
        * { box-sizing: border-box; }
        body, html {
            margin: 0;
            padding: 0;
            background: var(--bg);
            color: var(--text);
            font-family: 'Inter', 'Segoe UI', system-ui, -apple-system, sans-serif;
            min-height: 100vh;
        }
        a { color: var(--accent); text-decoration: none; }
        a:hover { text-decoration: underline; }

        /* Top Header */
        header {
            background: var(--panel);
            border-bottom: 1px solid var(--border);
            padding: 14px 24px;
            display: flex;
            flex-wrap: wrap;
            gap: 14px;
            align-items: center;
            justify-content: space-between;
            position: sticky;
            top: 0;
            z-index: 50;
        }
        .brand {
            display: flex;
            flex-direction: column;
            gap: 4px;
        }
        .brand h1 {
            margin: 0;
            font-size: 1.25rem;
            letter-spacing: -0.02em;
            color: #fff;
            display: flex;
            align-items: center;
            gap: 8px;
        }
        .stats-bar {
            display: flex;
            flex-wrap: wrap;
            gap: 8px;
            font-size: 0.78rem;
            color: var(--muted);
        }
        .stat-pill {
            background: var(--card);
            border: 1px solid var(--border);
            padding: 3px 9px;
            border-radius: 999px;
        }
        .stat-pill strong { color: #fff; }
        .stat-pill.hot strong { color: var(--gold); }

        .header-actions {
            display: flex;
            flex-wrap: wrap;
            gap: 8px;
            align-items: center;
        }
        button {
            cursor: pointer;
            font-family: inherit;
            border-radius: 8px;
            border: 1px solid var(--border);
            background: var(--card);
            color: var(--text);
            padding: 8px 13px;
            font-size: 0.85rem;
            font-weight: 600;
            transition: all 0.15s ease;
        }
        button:hover { background: var(--card-hover); border-color: #465066; }
        button.primary {
            background: var(--teal);
            color: #091015;
            border-color: var(--teal);
        }
        button.primary:hover { filter: brightness(1.08); }
        button.accent {
            background: #1e3a5f;
            border-color: var(--accent);
            color: #e0f2fe;
        }
        button.small { padding: 5px 10px; font-size: 0.78rem; }
        button:disabled { opacity: 0.5; cursor: not-allowed; }

        /* Tabs Bar */
        nav.tabs {
            background: var(--panel);
            border-bottom: 1px solid var(--border);
            padding: 0 24px;
            display: flex;
            gap: 6px;
            overflow-x: auto;
        }
        .tab-btn {
            background: transparent;
            border: none;
            border-bottom: 3px solid transparent;
            border-radius: 0;
            padding: 12px 16px;
            color: var(--muted);
            font-size: 0.9rem;
        }
        .tab-btn:hover { color: #fff; background: rgba(255,255,255,0.03); }
        .tab-btn.active {
            color: var(--teal);
            border-bottom-color: var(--teal);
        }

        main {
            max-width: 1460px;
            margin: 0 auto;
            padding: 20px 24px 48px;
        }
        .view-pane { display: none; }
        .view-pane.active { display: block; }

        /* Date Ribbon */
        .date-ribbon {
            display: flex;
            gap: 8px;
            overflow-x: auto;
            padding-bottom: 10px;
            margin-bottom: 16px;
        }
        .date-chip {
            flex: 0 0 auto;
            background: var(--card);
            border: 1px solid var(--border);
            border-radius: 10px;
            padding: 8px 12px;
            text-align: left;
            min-width: 120px;
        }
        .date-chip.active {
            border-color: var(--teal);
            background: rgba(45, 212, 191, 0.12);
        }
        .date-chip .d-day { font-weight: 700; color: #fff; font-size: 0.9rem; display: block; }
        .date-chip .d-meta { font-size: 0.74rem; color: var(--muted); margin-top: 2px; display: block; }

        /* Controls / Filter Bar */
        .filter-toolbar {
            display: flex;
            flex-wrap: wrap;
            gap: 10px;
            align-items: center;
            background: var(--panel);
            border: 1px solid var(--border);
            border-radius: 12px;
            padding: 12px 16px;
            margin-bottom: 18px;
        }
        .filter-toolbar input[type="text"] {
            flex: 1 1 240px;
            background: var(--bg);
            border: 1px solid var(--border);
            color: #fff;
            padding: 8px 12px;
            border-radius: 8px;
            font-size: 0.88rem;
        }
        .pill-toggle {
            background: var(--card);
            border: 1px solid var(--border);
            color: var(--muted);
            padding: 7px 12px;
            border-radius: 999px;
            font-size: 0.82rem;
        }
        .pill-toggle.active {
            background: rgba(250, 204, 21, 0.14);
            border-color: var(--gold);
            color: var(--gold);
        }

        /* Concept Grid */
        .concepts-grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(380px, 1fr));
            gap: 16px;
        }
        .concept-card {
            background: var(--card);
            border: 1px solid var(--border);
            border-radius: 12px;
            padding: 16px;
            display: flex;
            flex-direction: column;
            gap: 10px;
            transition: border-color 0.15s;
        }
        .concept-card:hover { border-color: #465066; }
        .concept-card.political { border-left: 4px solid var(--gold); }
        .concept-head {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            gap: 10px;
        }
        .concept-title {
            font-size: 1.08rem;
            font-weight: 700;
            color: #fff;
            margin: 0;
        }
        .badges {
            display: flex;
            flex-wrap: wrap;
            gap: 6px;
        }
        .badge {
            font-size: 0.72rem;
            font-weight: 700;
            padding: 2px 8px;
            border-radius: 999px;
            border: 1px solid var(--border);
            background: var(--bg);
            color: var(--muted);
        }
        .badge.pol { color: var(--gold); border-color: rgba(250, 204, 21, 0.45); background: rgba(250, 204, 21, 0.08); }
        .badge.burst { color: var(--orange); border-color: rgba(251, 146, 60, 0.45); background: rgba(251, 146, 60, 0.08); }
        .badge.portals { color: var(--teal); border-color: rgba(45, 212, 191, 0.4); }
        .badge.yt-hot { color: #fecaca; border-color: var(--red); background: rgba(248, 113, 113, 0.16); }

        .rel-list {
            display: flex;
            flex-direction: column;
            gap: 5px;
            background: rgba(15, 17, 21, 0.6);
            border: 1px solid var(--border);
            border-radius: 8px;
            padding: 8px 10px;
        }
        .rel-row {
            font-size: 0.8rem;
            display: flex;
            flex-wrap: wrap;
            align-items: center;
            gap: 5px;
        }
        .rel-ent { color: #fff; font-weight: 600; }
        .rel-edge {
            background: rgba(56, 189, 248, 0.16);
            color: var(--accent);
            border: 1px solid rgba(56, 189, 248, 0.35);
            border-radius: 6px;
            padding: 1px 6px;
            font-size: 0.74rem;
        }

        .headlines-list {
            list-style: none;
            margin: 0;
            padding: 0;
            display: flex;
            flex-direction: column;
            gap: 6px;
        }
        .headlines-list li {
            font-size: 0.83rem;
            line-height: 1.35;
            padding-left: 8px;
            border-left: 2px solid var(--border);
        }
        .headlines-list li a { color: #dbeafe; }
        .headlines-list .meta {
            color: var(--muted);
            font-size: 0.72rem;
            margin-left: 6px;
        }
        .card-footer {
            margin-top: auto;
            padding-top: 8px;
            border-top: 1px solid var(--border);
            display: flex;
            gap: 8px;
            flex-wrap: wrap;
        }

        /* GLiNER2 dedicated strip */
        .subpanel {
            margin-top: 22px;
            background: var(--panel);
            border: 1px solid var(--border);
            border-radius: 12px;
            padding: 16px;
        }
        .subpanel h3 {
            margin: 0 0 12px 0;
            font-size: 0.98rem;
            color: var(--teal);
        }
        .relations-table {
            width: 100%;
            border-collapse: collapse;
            font-size: 0.83rem;
        }
        .relations-table th, .relations-table td {
            text-align: left;
            padding: 8px 10px;
            border-bottom: 1px solid var(--border);
        }
        .relations-table th { color: var(--muted); font-weight: 600; }

        /* YouTube Grid */
        .yt-chips {
            display: flex;
            flex-wrap: wrap;
            gap: 6px;
            margin-bottom: 14px;
        }
        .yt-grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(310px, 1fr));
            gap: 16px;
        }
        .yt-card {
            background: var(--card);
            border: 1px solid var(--border);
            border-radius: 12px;
            overflow: hidden;
            display: flex;
            flex-direction: column;
        }
        .yt-card.outlier-hit { border-color: var(--red); box-shadow: 0 0 0 1px rgba(248, 113, 113, 0.25); }
        .yt-thumb-wrap { position: relative; aspect-ratio: 16/9; background: #000; }
        .yt-thumb-wrap img { width: 100%; height: 100%; object-fit: cover; display: block; }
        .yt-outlier-tag {
            position: absolute;
            top: 8px;
            right: 8px;
            background: rgba(15, 17, 21, 0.9);
            color: var(--gold);
            border: 1px solid var(--gold);
            padding: 3px 8px;
            border-radius: 999px;
            font-size: 0.74rem;
            font-weight: 700;
        }
        .yt-outlier-tag.super {
            background: #991b1b;
            color: #fff;
            border-color: #fca5a5;
        }
        .yt-body { padding: 12px 14px; display: flex; flex-direction: column; gap: 6px; flex: 1; }
        .yt-title { font-weight: 700; font-size: 0.92rem; line-height: 1.3; color: #fff; }
        .yt-channel { font-size: 0.8rem; color: var(--muted); }
        .yt-metrics {
            margin-top: auto;
            padding-top: 8px;
            border-top: 1px solid var(--border);
            display: grid;
            grid-template-columns: repeat(2, 1fr);
            gap: 6px;
            font-size: 0.76rem;
            color: var(--muted);
        }
        .yt-metrics strong { color: #fff; }

        /* Graph View */
        .graph-layout {
            display: grid;
            grid-template-columns: 1fr 360px;
            gap: 16px;
            height: 74vh;
            min-height: 520px;
        }
        @media (max-width: 980px) {
            .graph-layout { grid-template-columns: 1fr; height: auto; }
            #graph-box { height: 480px; }
        }
        #graph-box {
            background: var(--panel);
            border: 1px solid var(--border);
            border-radius: 12px;
            position: relative;
            overflow: hidden;
        }
        #graph-box svg { width: 100%; height: 100%; display: block; }
        .graph-legend {
            position: absolute;
            bottom: 12px;
            left: 12px;
            background: rgba(15, 17, 21, 0.86);
            border: 1px solid var(--border);
            padding: 8px 12px;
            border-radius: 8px;
            font-size: 0.74rem;
            display: flex;
            flex-wrap: wrap;
            gap: 10px;
        }
        .graph-sidebar {
            background: var(--panel);
            border: 1px solid var(--border);
            border-radius: 12px;
            padding: 14px;
            overflow-y: auto;
        }
        .empty-state {
            padding: 36px;
            text-align: center;
            color: var(--muted);
            background: var(--panel);
            border: 1px dashed var(--border);
            border-radius: 12px;
        }
        .banner-status {
            font-size: 0.82rem;
            padding: 8px 12px;
            border-radius: 8px;
            margin-bottom: 14px;
            border: 1px solid rgba(56, 189, 248, 0.4);
            background: rgba(56, 189, 248, 0.08);
            color: #bae6fd;
            display: none;
        }
    </style>
    <script src="https://d3js.org/d3.v7.min.js"></script>
    <script src="https://cdnjs.cloudflare.com/ajax/libs/sql.js/1.8.0/sql-wasm.js"></script>
</head>
<body>

<header>
    <div class="brand">
        <h1>⏱️ Timeline Token × Democracia Radar</h1>
        <div class="stats-bar" id="stats-bar">
            <span class="stat-pill">Cargando métricas...</span>
        </div>
    </div>
    <div class="header-actions">
        <button id="btn-wasm-mode" onclick="toggleStaticMode()">📦 Visor .db.gz (WASM)</button>
        <input type="file" id="db-file-input" accept=".db,.sqlite,.gz" style="display:none" onchange="handleLocalDBFile(event)">
        <button id="btn-open-db" onclick="document.getElementById('db-file-input').click()">📂 Abrir .db/.gz</button>
        <button id="btn-rebuild" class="accent" onclick="triggerJob('rebuild')">⚡ Recalcular Conceptos + GLiNER2</button>
        <button id="btn-daily" class="primary" onclick="triggerJob('daily')">🔄 Ejecutar Pasada Diaria</button>
    </div>
</header>

<nav class="tabs">
    <button class="tab-btn active" data-tab="timeline" onclick="switchTab('timeline')">📅 Timeline Cronológico</button>
    <button class="tab-btn" data-tab="youtube" onclick="switchTab('youtube')">🎬 Radar YouTube & Democracia</button>
    <button class="tab-btn" data-tab="graph" onclick="switchTab('graph')">🕸️ Grafo GLiNER2 & Mapa Semántico</button>
    <button class="tab-btn" data-tab="lifecycle" onclick="switchTab('lifecycle')">📉 Ciclo de Vida</button>
</nav>

<main>
    <div id="job-banner" class="banner-status"></div>

    <!-- VIEW 1: CHRONOLOGICAL TIMELINE -->
    <section id="view-timeline" class="view-pane active">
        <div id="date-ribbon" class="date-ribbon"></div>

        <div class="filter-toolbar">
            <input type="text" id="tl-search" placeholder="Filtrar concepto o titular (ej: España, Constitución, Irán, Trump)..." onkeydown="if(event.key==='Enter') loadTimeline()">
            <button id="btn-pol-filter" class="pill-toggle" onclick="togglePoliticalFilter()">🎯 Solo Política / Democracia</button>
            <button onclick="loadTimeline()">Buscar</button>
        </div>

        <div id="concepts-grid" class="concepts-grid"></div>

        <div class="subpanel">
            <h3>🤝 Relaciones Extraídas por GLiNER2 en la Fecha Seleccionada</h3>
            <div id="day-relations-container"></div>
        </div>
    </section>

    <!-- VIEW 2: YOUTUBE & DEMOCRACIA OUTLIER RADAR -->
    <section id="view-youtube" class="view-pane">
        <div class="filter-toolbar">
            <input type="text" id="yt-concept-input" placeholder="Buscar concepto de actualidad en YouTube (ej: Democracia España, Aranceles, Irán)..." onkeydown="if(event.key==='Enter') loadYouTube(true)">
            <button id="btn-yt-outliers" class="pill-toggle" onclick="toggleOutliersOnly()">🔥 Solo Outliers (&ge; 5x visitas/subs)</button>
            <button onclick="loadYouTube(false)">Filtrar caché</button>
            <button id="btn-yt-live" class="primary" onclick="loadYouTube(true)">🎬 Buscar en vivo (YouTube API)</button>
        </div>
        <div class="yt-chips" id="yt-quick-chips"></div>
        <div id="yt-error-box" class="banner-status"></div>
        <div id="yt-grid" class="yt-grid"></div>
    </section>

    <!-- VIEW 3: GRAPH -->
    <section id="view-graph" class="view-pane">
        <div class="filter-toolbar">
            <input type="text" id="graph-search" placeholder="Filtrar nodo o relación..." onkeydown="if(event.key==='Enter') loadGraph()">
            <button id="btn-graph-pol" class="pill-toggle" onclick="toggleGraphPol()">🎯 Solo Política / Democracia</button>
            <button onclick="loadGraph()">Actualizar Grafo</button>
        </div>
        <div class="graph-layout">
            <div id="graph-box">
                <svg id="d3-svg"></svg>
                <div class="graph-legend">
                    <span><strong style="color:#facc15;">●</strong> Político / Institucional</span>
                    <span><strong style="color:#38bdf8;">●</strong> Entidad GLiNER2</span>
                    <span><strong style="color:#2dd4bf;">●</strong> Concepto del Día</span>
                    <span><strong style="color:#fb923c;">━━▶</strong> Relación GLiNER2</span>
                    <span><strong style="color:#64748b;">━━</strong> Co-ocurrencia</span>
                </div>
            </div>
            <aside class="graph-sidebar" id="graph-sidebar">
                <h3 style="margin-top:0;color:var(--teal);">Inspector de Nodo / Relaciones</h3>
                <p style="color:var(--muted);font-size:0.85rem;">Haz clic en cualquier nodo del grafo para inspeccionar sus relaciones dirigidas y buscar vídeos en YouTube.</p>
            </aside>
        </div>
    </section>

    <!-- VIEW 4: NEWS LIFECYCLE -->
    <section id="view-lifecycle" class="view-pane">
        <div class="filter-toolbar">
            <input type="text" id="lc-search" placeholder="Buscar ciclo de vida (ej: adamuz, G20, Cuba, Black Friday)..." onkeydown="if(event.key==='Enter') loadLifecycle()">
            <button onclick="loadLifecycle()">Analizar ciclo</button>
        </div>

        <div id="lc-top-chips" style="display:flex;flex-wrap:wrap;gap:8px;margin-bottom:16px;"></div>

        <div id="lc-result" style="display:none;background:rgba(255,255,255,0.02);border:1px solid rgba(255,255,255,0.08);border-radius:10px;padding:18px;">
            <div style="display:flex;justify-content:space-between;align-items:baseline;flex-wrap:wrap;gap:8px;margin-bottom:12px;">
                <h3 id="lc-title" style="margin:0;color:var(--teal);"></h3>
                <span id="lc-source" style="font-size:0.78rem;color:var(--muted);"></span>
            </div>
            <div id="lc-metrics" style="display:grid;grid-template-columns:repeat(auto-fit,minmax(130px,1fr));gap:10px;margin-bottom:16px;"></div>
            <div id="lc-chart" style="width:100%;overflow-x:auto;margin-bottom:16px;"></div>
            <div id="lc-displacing"></div>
        </div>
        <div id="lc-empty" style="color:var(--muted);font-size:0.9rem;">Selecciona uno de los temas destacados o busca cualquier noticia (ej. <b>adamuz</b>) para ver cómo nace, estalla y muere.</div>
    </section>
</main>

<script>
    let state = {
        selectedDate: '',
        onlyPolitical: false,
        onlyOutliers: false,
        graphOnlyPolitical: false,
        currentTab: 'timeline',
        availableDates: [],
        lastTimelineConcepts: [],
        lastDayRelations: [],
        jobTimer: null,
        staticMode: false,
        apiAvailable: false,
        sqlDB: null,
        wasmBannerText: ''
    };

    async function loadLifecycleList() {
        const container = document.getElementById('lc-top-chips');
        if (!container || container.dataset.loaded === '1') return;
        try {
            let items = [];
            if (state.staticMode && state.sqlDB) {
                items = sqlAll(
                    "SELECT concept, MIN(event_date) AS birth_date, MAX(event_date) AS last_seen, COUNT(*) AS active_days, MAX(news_count) AS peak_news, ROUND(MAX(burst_score), 2) AS max_burst, SUM(news_count) AS total_news FROM daily_concepts WHERE news_count >= 3 GROUP BY concept HAVING active_days >= 2 AND active_days <= 45 ORDER BY (MAX(burst_score) * MAX(news_count)) DESC LIMIT 15"
                );
            } else {
                const res = await fetch('/api/lifecycle?limit=15');
                const data = await res.json();
                items = data.lifecycles || [];
            }
            container.innerHTML = items.map(it =>
                '<button class="pill-toggle" onclick="document.getElementById(\'lc-search\').value=\'' + esc(it.concept).replace(/'/g, "\\'") + '\';loadLifecycle()">' +
                esc(it.concept) + ' <span style="opacity:0.65;font-size:0.75em;">(' + it.active_days + 'd · ' + it.peak_news + ')</span></button>'
            ).join('');
            container.dataset.loaded = '1';
        } catch (e) {
            container.innerHTML = '<span style="color:var(--muted);font-size:0.85rem;">No se pudo cargar /api/lifecycle</span>';
        }
    }

    function computeLifecycleStatic(term) {
        let source = 'daily_concepts';
        let series = sqlAll(
            'SELECT event_date AS date, news_count, portal_count, ROUND(burst_score, 2) AS burst_score FROM daily_concepts WHERE LOWER(concept) = LOWER(?) ORDER BY event_date ASC',
            [term]
        );
        if (series.length === 0) {
            source = 'news_title';
            series = sqlAll(
                "SELECT substr(COALESCE(published_date, created_at), 1, 10) AS date, COUNT(*) AS news_count FROM news WHERE LOWER(title) LIKE ? GROUP BY date HAVING length(date) = 10 ORDER BY date ASC",
                ['%' + term.toLowerCase() + '%']
            );
        }
        const resp = { concept: term, source, series, resurgences: [], displacing_concepts: [] };
        if (series.length === 0) return resp;

        resp.birth_date = series[0].date;
        resp.last_seen = series[series.length - 1].date;
        resp.active_days = series.length;
        let peakIdx = 0;
        let total = 0;
        series.forEach((p, i) => {
            total += Number(p.news_count) || 0;
            if ((Number(p.news_count) || 0) > (Number(series[peakIdx].news_count) || 0)) peakIdx = i;
        });
        resp.total_news = total;
        resp.peak_date = series[peakIdx].date;
        resp.peak_count = Number(series[peakIdx].news_count) || 0;
        const t0 = new Date(resp.birth_date + 'T00:00:00Z');
        const t1 = new Date(resp.last_seen + 'T00:00:00Z');
        resp.duration_days = Math.round((t1 - t0) / 86400000) + 1;

        const decayThr = resp.peak_count * 0.20;
        for (let i = peakIdx + 1; i < series.length; i++) {
            if (Number(series[i].news_count) <= decayThr) { resp.decay_date = series[i].date; break; }
        }
        const resThr = Math.max(5, resp.peak_count * 0.35);
        for (let i = peakIdx + 2; i < series.length - 1; i++) {
            const prev = Number(series[i - 1].news_count), cur = Number(series[i].news_count), next = Number(series[i + 1].news_count);
            if (cur >= prev && cur >= next && cur >= resThr) resp.resurgences.push(series[i]);
        }
        const peakT = new Date(resp.peak_date + 'T00:00:00Z');
        const ws = new Date(peakT.getTime() + 1 * 86400000).toISOString().slice(0, 10);
        const we = new Date(peakT.getTime() + 5 * 86400000).toISOString().slice(0, 10);
        resp.displacing_concepts = sqlAll(
            'SELECT event_date AS date, concept, news_count, ROUND(burst_score, 2) AS burst_score FROM daily_concepts WHERE event_date BETWEEN ? AND ? AND LOWER(concept) != LOWER(?) AND burst_score >= 3.0 ORDER BY burst_score DESC, news_count DESC LIMIT 10',
            [ws, we, term]
        );
        if (series.length > 1 && Number(series[series.length - 1].news_count) <= decayThr) {
            resp.death_date = resp.last_seen;
        }
        return resp;
    }

    async function loadLifecycle() {
        const q = (document.getElementById('lc-search').value || '').trim();
        if (!q) return;
        const resultEl = document.getElementById('lc-result');
        const emptyEl = document.getElementById('lc-empty');
        try {
            let d;
            if (state.staticMode && state.sqlDB) {
                d = computeLifecycleStatic(q);
            } else {
                const res = await fetch('/api/lifecycle?q=' + encodeURIComponent(q));
                d = await res.json();
            }
            if (!d.series || d.series.length === 0) {
                resultEl.style.display = 'none';
                emptyEl.style.display = 'block';
                emptyEl.innerHTML = 'No se encontraron datos para <b>' + esc(q) + '</b>.';
                return;
            }
            emptyEl.style.display = 'none';
            resultEl.style.display = 'block';
            document.getElementById('lc-title').textContent = d.concept;
            document.getElementById('lc-source').textContent = 'Fuente: ' + d.source;

            const metrics = [
                ['Nacimiento', d.birth_date],
                ['Pico', d.peak_date + ' (' + d.peak_count + ')'],
                ['Decaimiento', d.decay_date || '—'],
                ['Último día', d.last_seen],
                ['Días activos', d.active_days + ' / ' + d.duration_days],
                ['Total noticias', d.total_news]
            ];
            document.getElementById('lc-metrics').innerHTML = metrics.map(m =>
                '<div style="background:rgba(255,255,255,0.03);border:1px solid rgba(255,255,255,0.06);border-radius:8px;padding:8px 10px;">' +
                '<div style="font-size:0.72rem;color:var(--muted);">' + m[0] + '</div>' +
                '<div style="font-size:0.95rem;font-weight:600;">' + esc(String(m[1])) + '</div></div>'
            ).join('');

            const w = Math.max(600, d.series.length * 28);
            const h = 190;
            const padB = 34;
            const maxVal = Math.max(...d.series.map(p => p.news_count), 1);
            const resurgenceDates = new Set((d.resurgences || []).map(r => r.date));
            const barW = Math.max(10, Math.floor((w - 20) / d.series.length) - 4);
            let bars = '';
            d.series.forEach((p, i) => {
                const bh = Math.max(2, Math.round((p.news_count / maxVal) * (h - padB - 20)));
                const x = 10 + i * ((w - 20) / d.series.length);
                const y = h - padB - bh;
                const fill = p.date === d.peak_date ? '#ff6b6b' : (resurgenceDates.has(p.date) ? '#f5b041' : '#38bdf8');
                bars += '<rect x="' + x.toFixed(1) + '" y="' + y + '" width="' + barW + '" height="' + bh + '" rx="3" fill="' + fill + '"><title>' + p.date + ': ' + p.news_count + ' noticias</title></rect>';
                if (i === 0 || i === d.series.length - 1 || p.date === d.peak_date || i % Math.max(1, Math.floor(d.series.length / 8)) === 0) {
                    bars += '<text x="' + (x + barW / 2).toFixed(1) + '" y="' + (h - 14) + '" fill="#94a3b8" font-size="10" text-anchor="middle">' + p.date.slice(5) + '</text>';
                }
            });
            document.getElementById('lc-chart').innerHTML =
                '<svg width="' + w + '" height="' + h + '" style="display:block;">' + bars + '</svg>' +
                '<div style="font-size:0.75rem;color:var(--muted);margin-top:4px;">' +
                '<span style="color:#ff6b6b;">■</span> Pico principal &nbsp; ' +
                '<span style="color:#f5b041;">■</span> Rebrote &nbsp; ' +
                '<span style="color:#38bdf8;">■</span> Volumen diario</div>';

            const disp = d.displacing_concepts || [];
            if (disp.length > 0) {
                document.getElementById('lc-displacing').innerHTML =
                    '<h4 style="margin:0 0 8px 0;font-size:0.9rem;color:#e2e8f0;">Conceptos que estallaron mientras caía (ventana +1 a +5 días tras el pico)</h4>' +
                    '<table class="relations-table"><thead><tr><th>Fecha</th><th>Concepto</th><th>Noticias</th><th>Burst</th></tr></thead><tbody>' +
                    disp.map(c => '<tr><td>' + esc(c.date) + '</td><td><b>' + esc(c.concept) + '</b></td><td>' + c.news_count + '</td><td>' + c.burst_score + '</td></tr>').join('') +
                    '</tbody></table>';
            } else {
                document.getElementById('lc-displacing').innerHTML = '<div style="font-size:0.85rem;color:var(--muted);">No se detectaron picos fuertes en la ventana posterior al pico.</div>';
            }
        } catch (e) {
            emptyEl.style.display = 'block';
            emptyEl.textContent = 'Error consultando /api/lifecycle: ' + e.message;
        }
    }

    function esc(s) {
        if (!s) return '';
        return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
    }

    function fmtNum(n) {
        return Number(n || 0).toLocaleString('es-ES');
    }

    function switchTab(tab) {
        state.currentTab = tab;
        document.querySelectorAll('.tab-btn').forEach(b => {
            b.classList.toggle('active', b.dataset.tab === tab);
        });
        document.querySelectorAll('.view-pane').forEach(p => {
            p.classList.toggle('active', p.id === 'view-' + tab);
        });
        if (tab === 'youtube') loadYouTube(false);
        if (tab === 'graph') loadGraph();
        if (tab === 'lifecycle') loadLifecycleList();
    }

    async function decompressGzipIfNeeded(arrayBuffer, label) {
        let u8 = new Uint8Array(arrayBuffer);
        if (u8.length >= 2 && u8[0] === 0x1f && u8[1] === 0x8b) {
            if (typeof DecompressionStream === 'undefined') {
                throw new Error('Tu navegador no soporta DecompressionStream("gzip"). Usa Chrome/Edge/Firefox moderno.');
            }
            const ds = new DecompressionStream('gzip');
            const stream = new Blob([u8]).stream().pipeThrough(ds);
            const outBuf = await new Response(stream).arrayBuffer();
            u8 = new Uint8Array(outBuf);
        }
        // Validate "SQLite" header bytes
        if (u8.length < 16 || u8[0] !== 0x53 || u8[1] !== 0x51 || u8[2] !== 0x4c || u8[3] !== 0x69 || u8[4] !== 0x74 || u8[5] !== 0x65) {
            throw new Error('El archivo no es una base SQLite válida (' + (label || 'snapshot') + ')');
        }
        return u8;
    }

    function syncModeUI() {
        const isStatic = state.staticMode;
        const btnRebuild = document.getElementById('btn-rebuild');
        const btnDaily = document.getElementById('btn-daily');
        const btnYtLive = document.getElementById('btn-yt-live');
        const btnWasm = document.getElementById('btn-wasm-mode');
        const banner = document.getElementById('job-banner');

        if (btnRebuild) btnRebuild.style.display = isStatic ? 'none' : '';
        if (btnDaily) btnDaily.style.display = isStatic ? 'none' : '';
        if (btnYtLive) btnYtLive.style.display = isStatic ? 'none' : '';

        if (btnWasm) {
            if (isStatic) {
                btnWasm.innerText = state.apiAvailable ? '🌐 Volver a API Local' : '🔄 Recargar .db.gz';
                btnWasm.classList.add('accent');
            } else {
                btnWasm.innerText = '📦 Visor .db.gz (WASM)';
                btnWasm.classList.remove('accent');
            }
        }

        if (isStatic && state.wasmBannerText) {
            banner.style.display = 'block';
            banner.innerText = state.wasmBannerText;
        }
    }

    async function initStaticSQLite(customBytes, sourceLabel) {
        const banner = document.getElementById('job-banner');
        const label = sourceLabel || 'news_viewer.db.gz';
        banner.style.display = 'block';
        banner.innerText = '⏳ Descargando y descomprimiendo ' + label + ' en el navegador (SQLite WASM)...';

        if (state.jobTimer) {
            clearInterval(state.jobTimer);
            state.jobTimer = null;
        }

        const SQL = await initSqlJs({
            locateFile: file => 'https://cdnjs.cloudflare.com/ajax/libs/sql.js/1.8.0/' + file
        });
        state.SQL = SQL;

        let rawBuf;
        let actualName = label;
        if (customBytes) {
            rawBuf = customBytes;
        } else {
            let res = await fetch('news_viewer.db.gz');
            if (!res.ok) {
                actualName = 'news_central.db.gz';
                res = await fetch('news_central.db.gz');
            }
            if (!res.ok) {
                actualName = 'news_central.db';
                res = await fetch('news_central.db');
            }
            if (!res.ok) {
                throw new Error('No se pudo descargar news_viewer.db.gz ni news_central.db.gz (HTTP ' + res.status + ')');
            }
            rawBuf = await res.arrayBuffer();
        }

        const compressedBytes = rawBuf.byteLength;
        const dbBytes = await decompressGzipIfNeeded(rawBuf, actualName);

        if (state.sqlDB) {
            try { state.sqlDB.close(); } catch (_) {}
        }
        state.sqlDB = new SQL.Database(dbBytes);
        state.staticMode = true;
        state.loadedChunks = state.loadedChunks || {};

        const compMB = (compressedBytes / (1024 * 1024)).toFixed(2);
        const rawMB = (dbBytes.byteLength / (1024 * 1024)).toFixed(2);
        state.wasmBannerText = '📦 Modo Visor Estático (SQLite WASM): ' + actualName + ' (' + compMB + ' MB → ' + rawMB + ' MB)';

        // Cargar manifest de chunks mensuales si existe
        try {
            const mRes = await fetch('data/manifest.json');
            if (mRes.ok) {
                state.manifest = await mRes.json();
                const chunks = (state.manifest && state.manifest.chunks) ? state.manifest.chunks : [];
                if (chunks.length > 0) {
                    state.wasmBannerText += ' · ' + chunks.length + ' chunks mensuales disponibles';
                }
            }
        } catch (_) {}

        syncModeUI();
    }

    async function loadMonthlyChunk(chunkFile, month) {
        if (!state.sqlDB || !state.SQL) return;
        if (state.loadedChunks && state.loadedChunks[month]) return;
        const banner = document.getElementById('job-banner');
        banner.style.display = 'block';
        banner.innerText = '⏳ Cargando chunk histórico ' + month + ' (' + chunkFile + ')...';
        const res = await fetch(chunkFile);
        if (!res.ok) throw new Error('HTTP ' + res.status + ' al cargar ' + chunkFile);
        const rawBuf = await res.arrayBuffer();
        const dbBytes = await decompressGzipIfNeeded(rawBuf, chunkFile);
        const chunkDB = new state.SQL.Database(dbBytes);
        try {
            const rows = chunkDB.exec("SELECT id, portal_id, title, summary, url, news_hash, published_date, media_type, language, region, created_at FROM news");
            if (rows && rows.length > 0 && rows[0].values.length > 0) {
                const stmt = state.sqlDB.prepare("INSERT OR IGNORE INTO news (id, portal_id, title, summary, url, news_hash, published_date, media_type, language, region, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)");
                state.sqlDB.run("BEGIN TRANSACTION");
                for (const v of rows[0].values) {
                    stmt.run(v);
                }
                state.sqlDB.run("COMMIT");
                stmt.free();
            }
            state.loadedChunks[month] = true;
            state.wasmBannerText += ' + [' + month + ']';
            syncModeUI();
        } finally {
            chunkDB.close();
        }
    }

    async function toggleStaticMode() {
        try {
            if (state.staticMode) {
                if (state.apiAvailable) {
                    state.staticMode = false;
                    state.selectedDate = '';
                    syncModeUI();
                    await loadOverview();
                    await loadTimeline();
                    if (state.currentTab === 'youtube') await loadYouTube(false);
                    if (state.currentTab === 'graph') await loadGraph();
                } else {
                    await initStaticSQLite();
                    state.selectedDate = '';
                    await loadOverview();
                    await loadTimeline();
                    if (state.currentTab === 'youtube') await loadYouTube(false);
                    if (state.currentTab === 'graph') await loadGraph();
                }
            } else {
                await initStaticSQLite();
                state.selectedDate = '';
                await loadOverview();
                await loadTimeline();
                if (state.currentTab === 'youtube') await loadYouTube(false);
                if (state.currentTab === 'graph') await loadGraph();
            }
        } catch (err) {
            alert('Error cambiando a visor WASM .db.gz: ' + err);
            console.error(err);
        }
    }

    async function handleLocalDBFile(event) {
        const file = event.target.files && event.target.files[0];
        if (!file) return;
        try {
            const buf = await file.arrayBuffer();
            await initStaticSQLite(buf, file.name);
            state.selectedDate = '';
            await loadOverview();
            await loadTimeline();
            if (state.currentTab === 'youtube') await loadYouTube(false);
            if (state.currentTab === 'graph') await loadGraph();
        } catch (err) {
            alert('No se pudo abrir ' + file.name + ': ' + err);
            console.error(err);
        } finally {
            event.target.value = '';
        }
    }

    function sqlAll(query, params) {
        if (!state.sqlDB) return [];
        const stmt = state.sqlDB.prepare(query);
        try {
            if (params && params.length > 0) stmt.bind(params);
            const rows = [];
            while (stmt.step()) {
                rows.push(stmt.getAsObject());
            }
            return rows;
        } catch (e) {
            console.warn('SQLite WASM query warning:', e, query);
            return [];
        } finally {
            stmt.free();
        }
    }

    function sqlScalar(query, params, fallback) {
        const rows = sqlAll(query, params);
        if (!rows || rows.length === 0) return fallback;
        const first = rows[0];
        const keys = Object.keys(first);
        return keys.length > 0 ? first[keys[0]] : fallback;
    }

    const POL_HINTS = ['democracia','eleccion','congreso','parlamento','senado','gobierno','partido','ley','tribunal','constitucion','constitución','españa','espana','estados unidos','ee uu','eeuu','ue','union europea','unión europea','otan','onu','ucrania','rusia','china','iran','irán','israel','trump','sanchez','sánchez','feijoo','abascal','pp','psoe','vox','sumar','podemos','junts','erc','pnv','arancel','aranceles','inflacion','inflación','guerra','corrupcion','corrupción','juez','fiscalia','fiscalía'];
    function isPoliticalHeuristic(label) {
        const low = (label || '').toLowerCase();
        return POL_HINTS.some(k => low.includes(k));
    }

    function staticGetOverview() {
        const dates = sqlAll(
            'SELECT dc.event_date as date, COUNT(*) as concepts, COALESCE(SUM(dc.news_count), 0) as news_hits, ' +
            'COALESCE((SELECT COUNT(*) FROM news_relations nr WHERE nr.event_date = dc.event_date), 0) as relations ' +
            'FROM daily_concepts dc GROUP BY dc.event_date ORDER BY dc.event_date DESC LIMIT 45'
        );
        const daily_runs = sqlAll(
            "SELECT run_date, status, COALESCE(CAST(started_at AS TEXT), '') as started_at, " +
            "COALESCE(CAST(finished_at AS TEXT), '') as finished_at, COALESCE(portals_ok, 0) as portals_ok, " +
            "COALESCE(news_added, 0) as news_added, COALESCE(concepts_extracted, 0) as concepts_extracted, " +
            "COALESCE(relations_extracted, 0) as relations_extracted, COALESCE(youtube_videos_fetched, 0) as youtube_videos_fetched, " +
            "COALESCE(notes, '') as notes FROM daily_runs ORDER BY run_date DESC LIMIT 15"
        );
        return {
            stats: {
                news: Number(sqlScalar('SELECT COUNT(*) FROM news', [], 0)) || 0,
                portals: Number(sqlScalar('SELECT COUNT(*) FROM portals', [], 0)) || 0,
                concepts: Number(sqlScalar('SELECT COUNT(*) FROM daily_concepts', [], 0)) || 0,
                relations: Number(sqlScalar('SELECT COUNT(*) FROM news_relations', [], 0)) || 0,
                yt_videos: Number(sqlScalar('SELECT COUNT(*) FROM youtube_concept_videos', [], 0)) || 0,
                outliers: Number(sqlScalar('SELECT COUNT(*) FROM youtube_concept_videos WHERE outlier_ratio >= 5.0', [], 0)) || 0
            },
            dates: dates,
            daily_runs: daily_runs,
            job: { running: false, mode: '', started_at: '' }
        };
    }

    function staticGetTimeline(selDate, onlyPol, q) {
        let d = (selDate || '').trim();
        if (!d) {
            d = String(sqlScalar("SELECT COALESCE(MAX(event_date), '') FROM daily_concepts", [], '') || '');
        }
        let sql =
            "SELECT dc.event_date, dc.concept, COALESCE(dc.entity_type, 'TOP') as entity_type, " +
            "dc.news_count, dc.portal_count, dc.burst_score, " +
            "COALESCE(dc.sample_titles, '[]') as sample_titles, COALESCE(dc.top_relations, '[]') as top_relations, " +
            "COALESCE(dc.is_political, 0) as is_political, " +
            "COALESCE((SELECT COUNT(*) FROM youtube_concept_videos yv WHERE lower(yv.concept) = lower(dc.concept)), 0) as youtube_count, " +
            "COALESCE((SELECT MAX(outlier_ratio) FROM youtube_concept_videos yv WHERE lower(yv.concept) = lower(dc.concept)), 0) as max_outlier " +
            "FROM daily_concepts dc WHERE 1=1";
        const params = [];
        if (d && d !== 'all') {
            sql += ' AND dc.event_date = ?';
            params.push(d);
        }
        if (onlyPol) {
            sql += ' AND dc.is_political = 1';
        }
        if (q) {
            sql += ' AND (lower(dc.concept) LIKE ? OR lower(dc.sample_titles) LIKE ?)';
            const like = '%' + q.toLowerCase() + '%';
            params.push(like, like);
        }
        sql += ' ORDER BY dc.event_date DESC, (dc.portal_count * 4 + dc.news_count + dc.burst_score * 2) DESC LIMIT 120';

        const rows = sqlAll(sql, params);
        const concepts = rows.map(r => {
            let samples = [];
            let relations = [];
            try { samples = JSON.parse(r.sample_titles || '[]') || []; } catch (_) {}
            try { relations = JSON.parse(r.top_relations || '[]') || []; } catch (_) {}
            return {
                event_date: r.event_date,
                concept: r.concept,
                entity_type: r.entity_type,
                news_count: Number(r.news_count || 0),
                portal_count: Number(r.portal_count || 0),
                burst_score: Number(r.burst_score || 0),
                samples: samples,
                relations: relations,
                is_political: Boolean(r.is_political),
                youtube_count: Number(r.youtube_count || 0),
                max_outlier: Number(r.max_outlier || 0)
            };
        });
        return { selected_date: d, concepts: concepts };
    }

    function staticGetRelations(evDate, concept) {
        let sql =
            "SELECT nr.id, COALESCE(nr.news_id, 0) as news_id, nr.head_entity as head, nr.relation, nr.tail_entity as tail, " +
            "COALESCE(nr.head_score, 0) as head_score, COALESCE(nr.tail_score, 0) as tail_score, COALESCE(nr.event_date, '') as event_date, " +
            "COALESCE(n.title, '') as title, COALESCE(n.url, '') as url, COALESCE(p.name, p.domain, '') as portal " +
            "FROM news_relations nr LEFT JOIN news n ON n.id = nr.news_id LEFT JOIN portals p ON p.id = n.portal_id WHERE 1=1";
        const params = [];
        if (evDate && evDate !== 'all') {
            sql += ' AND nr.event_date = ?';
            params.push(evDate);
        }
        if (concept) {
            sql += " AND (lower(nr.head_entity) LIKE ? OR lower(nr.tail_entity) LIKE ? OR lower(COALESCE(n.title, '')) LIKE ?)";
            const like = '%' + concept.toLowerCase() + '%';
            params.push(like, like, like);
        }
        sql += ' ORDER BY nr.event_date DESC, (nr.head_score + nr.tail_score) DESC LIMIT 200';
        return { relations: sqlAll(sql, params) };
    }

    function staticGetYouTube(concept, onlyOutliers) {
        let sql =
            "SELECT id, concept, COALESCE(event_date, '') as event_date, video_id, title, " +
            "COALESCE(channel_id, '') as channel_id, COALESCE(channel_title, '') as channel_title, " +
            "COALESCE(published_at, '') as published_at, COALESCE(thumbnail_url, '') as thumbnail_url, " +
            "COALESCE(view_count, 0) as view_count, COALESCE(like_count, 0) as like_count, " +
            "COALESCE(comment_count, 0) as comment_count, COALESCE(subscriber_count, 0) as subscriber_count, " +
            "COALESCE(outlier_ratio, 0) as outlier_ratio, COALESCE(CAST(updated_at AS TEXT), '') as updated_at " +
            "FROM youtube_concept_videos WHERE 1=1";
        const params = [];
        const c = (concept || '').trim();
        if (c) {
            sql += ' AND lower(concept) = lower(?)';
            params.push(c);
        }
        if (onlyOutliers) {
            sql += ' AND outlier_ratio >= 5.0';
        }
        sql += ' ORDER BY outlier_ratio DESC, view_count DESC LIMIT 120';
        return { concept: c, videos: sqlAll(sql, params) };
    }

    function staticGetGraph(evDate, onlyPol, q) {
        const nodeMap = {};
        const ensureNode = (label, typ, val, pol) => {
            const clean = (label || '').trim();
            if (!clean) return '';
            const key = clean.toLowerCase();
            if (nodeMap[key]) {
                nodeMap[key].value += val;
                if (pol) nodeMap[key].is_political = true;
                return nodeMap[key].id;
            }
            nodeMap[key] = { id: clean, value: Math.max(1, val), type: typ, is_political: Boolean(pol) };
            return clean;
        };

        const links = [];
        const seenLink = {};

        let relSQL = "SELECT head_entity, relation, tail_entity, COALESCE(event_date, '') as event_date FROM news_relations WHERE 1=1";
        const rParams = [];
        if (evDate && evDate !== 'all') {
            relSQL += ' AND event_date = ?';
            rParams.push(evDate);
        }
        if (q) {
            relSQL += ' AND (lower(head_entity) LIKE ? OR lower(tail_entity) LIKE ? OR lower(relation) LIKE ?)';
            const like = '%' + q.toLowerCase() + '%';
            rParams.push(like, like, like);
        }
        relSQL += ' ORDER BY (head_score + tail_score) DESC LIMIT 80';

        sqlAll(relSQL, rParams).forEach(r => {
            const hid = ensureNode(r.head_entity, 'REL', 4, isPoliticalHeuristic(r.head_entity));
            const tid = ensureNode(r.tail_entity, 'REL', 4, isPoliticalHeuristic(r.tail_entity));
            if (hid && tid && hid !== tid) {
                const k = hid + '|' + r.relation + '|' + tid;
                if (!seenLink[k]) {
                    seenLink[k] = true;
                    links.push({ source: hid, target: tid, label: r.relation, weight: 3, kind: 'gliner' });
                }
            }
        });

        let cSQL = "SELECT concept, COALESCE(entity_type, 'TOP') as entity_type, news_count, portal_count, COALESCE(is_political, 0) as is_political, COALESCE(sample_titles, '[]') as sample_titles FROM daily_concepts WHERE 1=1";
        const cParams = [];
        if (evDate && evDate !== 'all') {
            cSQL += ' AND event_date = ?';
            cParams.push(evDate);
        }
        if (onlyPol) {
            cSQL += ' AND is_political = 1';
        }
        if (q) {
            cSQL += ' AND (lower(concept) LIKE ? OR lower(sample_titles) LIKE ?)';
            const like = '%' + q.toLowerCase() + '%';
            cParams.push(like, like);
        }
        cSQL += ' ORDER BY (portal_count * 4 + news_count) DESC LIMIT 45';

        const cItems = [];
        sqlAll(cSQL, cParams).forEach(r => {
            const nid = ensureNode(r.concept, r.entity_type, Number(r.news_count || 0), Boolean(r.is_political));
            let samples = [];
            try { samples = JSON.parse(r.sample_titles || '[]') || []; } catch (_) {}
            const idSet = new Set();
            samples.forEach(s => { if (s && s.news_id) idSet.add(s.news_id); });
            if (nid) cItems.push({ id: nid, newsIDs: idSet });
        });

        for (let i = 0; i < cItems.length; i++) {
            for (let j = i + 1; j < cItems.length; j++) {
                let shared = 0;
                cItems[i].newsIDs.forEach(nid => {
                    if (cItems[j].newsIDs.has(nid)) shared++;
                });
                if (shared > 0) {
                    const k = cItems[i].id + '|co|' + cItems[j].id;
                    if (!seenLink[k]) {
                        seenLink[k] = true;
                        links.push({ source: cItems[i].id, target: cItems[j].id, label: 'co-ocurrencia (' + shared + ')', weight: shared, kind: 'cooccur' });
                    }
                }
            }
        }

        return { nodes: Object.values(nodeMap), links: links };
    }

    async function initDashboard() {
        try {
            const res = await fetch('/api/overview');
            if (!res.ok) throw new Error('HTTP ' + res.status);
            const data = await res.json();
            state.apiAvailable = true;
            state.staticMode = false;
            syncModeUI();
            applyOverviewData(data);
            await loadTimeline();
        } catch (err) {
            console.info('Backend /api no disponible, iniciando visor estático .db.gz:', err);
            state.apiAvailable = false;
            try {
                await initStaticSQLite();
                await loadOverview();
                await loadTimeline();
            } catch (wasmErr) {
                const banner = document.getElementById('job-banner');
                banner.style.display = 'block';
                banner.innerText = '⚠️ Error cargando snapshot SQLite: ' + wasmErr.message + '. Puedes abrir manualmente un archivo .db o .db.gz con el botón "📂 Abrir .db/.gz".';
                console.error(wasmErr);
            }
        }
    }

    function applyOverviewData(data) {
        const st = data.stats || {};
        const latestRun = (data.daily_runs && data.daily_runs.length > 0) ? data.daily_runs[0] : null;
        const runLabel = latestRun ? (latestRun.run_date + ' (' + latestRun.status + ')') : 'sin pasadas cron';

        document.getElementById('stats-bar').innerHTML =
            '<span class="stat-pill">📰 Noticias: <strong>' + fmtNum(st.news) + '</strong></span>' +
            '<span class="stat-pill">🌐 Portales: <strong>' + fmtNum(st.portals) + '</strong></span>' +
            '<span class="stat-pill">🧩 Conceptos/Día: <strong>' + fmtNum(st.concepts) + '</strong></span>' +
            '<span class="stat-pill">🤝 Relaciones GLiNER2: <strong>' + fmtNum(st.relations) + '</strong></span>' +
            '<span class="stat-pill">🎬 Vídeos YT: <strong>' + fmtNum(st.yt_videos) + '</strong></span>' +
            '<span class="stat-pill hot">🔥 Outliers (&ge;5x): <strong>' + fmtNum(st.outliers) + '</strong></span>' +
            '<span class="stat-pill">⏰ Cron: <strong>' + esc(runLabel) + '</strong></span>';

        state.availableDates = data.dates || [];
        if (!state.selectedDate && state.availableDates.length > 0) {
            state.selectedDate = state.availableDates[0].date;
        }
        renderDateRibbon();
        updateJobBanner(data.job);
    }

    async function loadOverview() {
        try {
            if (state.staticMode && state.sqlDB) {
                applyOverviewData(staticGetOverview());
                return;
            }
            const res = await fetch('/api/overview');
            const data = await res.json();
            applyOverviewData(data);
        } catch (e) {
            console.error(e);
        }
    }

    function updateJobBanner(job) {
        const banner = document.getElementById('job-banner');
        const btnRebuild = document.getElementById('btn-rebuild');
        const btnDaily = document.getElementById('btn-daily');

        if (state.staticMode) {
            if (state.wasmBannerText) {
                banner.style.display = 'block';
                banner.innerText = state.wasmBannerText;
            }
            return;
        }

        if (job && job.running) {
            banner.style.display = 'block';
            banner.innerText = '⏳ Ejecutando tarea en segundo plano (' + job.mode + ') iniciada a las ' + job.started_at + '... La vista se actualizará automáticamente al finalizar.';
            btnRebuild.disabled = true;
            btnDaily.disabled = true;
            if (!state.jobTimer) {
                state.jobTimer = setInterval(pollOverview, 4000);
            }
        } else {
            btnRebuild.disabled = false;
            btnDaily.disabled = false;
            if (state.jobTimer) {
                clearInterval(state.jobTimer);
                state.jobTimer = null;
                loadTimeline();
            }
            if (job && job.last_error) {
                banner.style.display = 'block';
                banner.innerText = '⚠️ Último aviso del proceso: ' + job.last_error;
            } else {
                banner.style.display = 'none';
            }
        }
    }

    async function pollOverview() {
        await loadOverview();
    }

    async function triggerJob(mode) {
        if (state.staticMode) return;
        try {
            const res = await fetch('/api/daily-run?mode=' + encodeURIComponent(mode), { method: 'POST' });
            const data = await res.json();
            if (data.started || data.running) {
                await loadOverview();
            }
        } catch (e) {
            alert('Error iniciando tarea: ' + e);
        }
    }

    function renderDateRibbon() {
        const el = document.getElementById('date-ribbon');
        let html = '<button class="date-chip ' + (state.selectedDate === 'all' ? 'active' : '') + '" onclick="selectDate(\'all\')">' +
            '<span class="d-day">🗓️ Todos los días</span>' +
            '<span class="d-meta">' + state.availableDates.length + ' fechas</span></button>';

        state.availableDates.forEach(d => {
            const active = (state.selectedDate === d.date) ? 'active' : '';
            html += '<button class="date-chip ' + active + '" onclick="selectDate(\'' + esc(d.date) + '\')">' +
                '<span class="d-day">' + esc(d.date) + '</span>' +
                '<span class="d-meta">' + d.concepts + ' conc · ' + d.relations + ' rel</span></button>';
        });
        el.innerHTML = html;
    }

    function selectDate(d) {
        state.selectedDate = d;
        renderDateRibbon();
        loadTimeline();
        if (state.currentTab === 'graph') loadGraph();
    }

    function togglePoliticalFilter() {
        state.onlyPolitical = !state.onlyPolitical;
        document.getElementById('btn-pol-filter').classList.toggle('active', state.onlyPolitical);
        loadTimeline();
    }

    async function loadTimeline() {
        const q = document.getElementById('tl-search').value.trim();
        let tlRes, relRes;
        if (state.staticMode && state.sqlDB) {
            tlRes = staticGetTimeline(state.selectedDate, state.onlyPolitical, q);
            relRes = staticGetRelations(state.selectedDate, q);
        } else {
            const url = '/api/timeline?date=' + encodeURIComponent(state.selectedDate || '') +
                '&only_political=' + (state.onlyPolitical ? '1' : '0') +
                '&q=' + encodeURIComponent(q);
            [tlRes, relRes] = await Promise.all([
                fetch(url).then(r => r.json()),
                fetch('/api/relations?date=' + encodeURIComponent(state.selectedDate || '') + '&concept=' + encodeURIComponent(q)).then(r => r.json())
            ]);
        }

        state.lastTimelineConcepts = tlRes.concepts || [];
        state.lastDayRelations = relRes.relations || [];
        renderConceptsGrid();
        renderDayRelations();
        renderQuickYouTubeChips();
    }

    function renderConceptsGrid() {
        const container = document.getElementById('concepts-grid');
        const items = state.lastTimelineConcepts;
        if (!items || items.length === 0) {
            container.innerHTML = '<div class="empty-state">No hay conceptos para los filtros seleccionados. Prueba a pulsar <strong>"Recalcular Conceptos + GLiNER2"</strong> si acabas de añadir noticias.</div>';
            return;
        }

        let html = '';
        items.forEach(c => {
            const polClass = c.is_political ? 'political' : '';
            html += '<article class="concept-card ' + polClass + '">' +
                '<div class="concept-head">' +
                    '<h3 class="concept-title">' + esc(c.concept) + '</h3>' +
                    '<span class="badge">' + esc(c.event_date) + '</span>' +
                '</div>' +
                '<div class="badges">' +
                    (c.is_political ? '<span class="badge pol">🏛️ Política / Democracia</span>' : '<span class="badge">' + esc(c.entity_type || 'TOP') + '</span>') +
                    '<span class="badge portals">🌐 ' + c.portal_count + ' portales</span>' +
                    '<span class="badge">📰 ' + c.news_count + ' menciones</span>' +
                    (c.burst_score >= 1.5 ? '<span class="badge burst">⚡ Burst ' + Number(c.burst_score).toFixed(1) + 'x</span>' : '') +
                    (c.youtube_count > 0 ? '<span class="badge ' + (c.max_outlier >= 5 ? 'yt-hot' : '') + '">🎬 ' + c.youtube_count + ' YT' + (c.max_outlier > 0 ? ' (máx ' + Number(c.max_outlier).toFixed(1) + 'x)' : '') + '</span>' : '') +
                '</div>';

            if (c.relations && c.relations.length > 0) {
                html += '<div class="rel-list">';
                c.relations.slice(0, 4).forEach(rel => {
                    html += '<div class="rel-row"><span class="rel-ent">' + esc(rel.head) + '</span> <span class="rel-edge">' + esc(rel.relation) + '</span> <span class="rel-ent">' + esc(rel.tail) + '</span></div>';
                });
                html += '</div>';
            }

            if (c.samples && c.samples.length > 0) {
                html += '<ul class="headlines-list">';
                c.samples.slice(0, 4).forEach(s => {
                    html += '<li><a href="' + esc(s.url) + '" target="_blank" rel="noopener">' + esc(s.title) + '</a><span class="meta">[' + esc(s.portal || s.region) + ']</span></li>';
                });
                html += '</ul>';
            }

            html += '<div class="card-footer">' +
                '<button class="small primary" onclick="openConceptInYouTube(\'' + esc(c.concept).replace(/&#39;/g, "\\'") + '\')">🎬 Ver en Radar YouTube</button>' +
                '<button class="small" onclick="openConceptInGraph(\'' + esc(c.concept).replace(/&#39;/g, "\\'") + '\')">🕸️ Ver en Grafo</button>' +
            '</div></article>';
        });
        container.innerHTML = html;
    }

    function renderDayRelations() {
        const el = document.getElementById('day-relations-container');
        const list = state.lastDayRelations;
        if (!list || list.length === 0) {
            el.innerHTML = '<p style="color:var(--muted);font-size:0.86rem;">No hay relaciones GLiNER2 extraídas todavía para esta selección. Pulsa <strong>Recalcular Conceptos + GLiNER2</strong> arriba.</p>';
            return;
        }
        let html = '<table class="relations-table"><thead><tr><th>Fecha</th><th>Entidad Origen</th><th>Relación (GLiNER2)</th><th>Entidad Destino</th><th>Confianza</th><th>Titular Origen</th></tr></thead><tbody>';
        list.slice(0, 50).forEach(r => {
            html += '<tr>' +
                '<td>' + esc(r.event_date) + '</td>' +
                '<td><strong>' + esc(r.head) + '</strong></td>' +
                '<td><span class="rel-edge">' + esc(r.relation) + '</span></td>' +
                '<td><strong>' + esc(r.tail) + '</strong></td>' +
                '<td style="color:var(--muted);">H:' + Number(r.head_score).toFixed(2) + ' T:' + Number(r.tail_score).toFixed(2) + '</td>' +
                '<td><a href="' + esc(r.url) + '" target="_blank">' + esc(r.title) + '</a> <span style="color:var(--muted);">(' + esc(r.portal) + ')</span></td>' +
            '</tr>';
        });
        html += '</tbody></table>';
        el.innerHTML = html;
    }

    function renderQuickYouTubeChips() {
        const el = document.getElementById('yt-quick-chips');
        const tops = state.lastTimelineConcepts.filter(c => c.is_political).slice(0, 8);
        const list = tops.length >= 4 ? tops : state.lastTimelineConcepts.slice(0, 8);
        let html = '<button class="small" onclick="clearYTFilter()">Todos los guardados</button>';
        list.forEach(c => {
            html += '<button class="small" onclick="openConceptInYouTube(\'' + esc(c.concept).replace(/&#39;/g, "\\'") + '\')">' + (c.is_political ? '🏛️ ' : '') + esc(c.concept) + '</button>';
        });
        el.innerHTML = html;
    }

    function clearYTFilter() {
        document.getElementById('yt-concept-input').value = '';
        loadYouTube(false);
    }

    function openConceptInYouTube(concept) {
        document.getElementById('yt-concept-input').value = concept;
        switchTab('youtube');
        loadYouTube(false);
    }

    function toggleOutliersOnly() {
        state.onlyOutliers = !state.onlyOutliers;
        document.getElementById('btn-yt-outliers').classList.toggle('active', state.onlyOutliers);
        loadYouTube(false);
    }

    async function loadYouTube(forceRefresh) {
        const concept = document.getElementById('yt-concept-input').value.trim();
        const errBox = document.getElementById('yt-error-box');
        errBox.style.display = 'none';

        let data;
        if (state.staticMode && state.sqlDB) {
            data = staticGetYouTube(concept, state.onlyOutliers);
        } else {
            const url = '/api/youtube?concept=' + encodeURIComponent(concept) +
                '&date=' + encodeURIComponent(state.selectedDate === 'all' ? '' : (state.selectedDate || '')) +
                '&outliers=' + (state.onlyOutliers ? '1' : '0') +
                '&refresh=' + (forceRefresh ? '1' : '0');

            data = await fetch(url).then(r => r.json());
            if (data.fetch_error) {
                errBox.style.display = 'block';
                errBox.innerText = 'Aviso YouTube API: ' + data.fetch_error;
            }
        }
        renderYouTubeGrid(data.videos || []);
        loadOverview();
    }

    function renderYouTubeGrid(videos) {
        const grid = document.getElementById('yt-grid');
        if (!videos || videos.length === 0) {
            const hint = state.staticMode
                ? 'No hay vídeos guardados en el snapshot para este filtro.'
                : 'No hay vídeos cacheados para esta consulta. Escribe un concepto arriba y pulsa <strong>"🎬 Buscar en vivo (YouTube API)"</strong> para consultar vídeos y calcular su Outlier Score (Visitas / Suscriptores).';
            grid.innerHTML = '<div class="empty-state">' + hint + '</div>';
            return;
        }
        let html = '';
        videos.forEach(v => {
            const isSuper = v.outlier_ratio >= 5.0;
            html += '<article class="yt-card ' + (isSuper ? 'outlier-hit' : '') + '">' +
                '<div class="yt-thumb-wrap">' +
                    '<a href="https://www.youtube.com/watch?v=' + esc(v.video_id) + '" target="_blank" rel="noopener">' +
                        '<img src="' + esc(v.thumbnail_url) + '" alt="' + esc(v.title) + '">' +
                    '</a>' +
                    '<span class="yt-outlier-tag ' + (isSuper ? 'super' : '') + '">' + (isSuper ? '🔥 Talkback Outlier ' : '⚡ Ratio ') + Number(v.outlier_ratio).toFixed(2) + 'x</span>' +
                '</div>' +
                '<div class="yt-body">' +
                    '<span class="badge pol" style="align-self:flex-start;">' + esc(v.concept) + '</span>' +
                    '<a class="yt-title" href="https://www.youtube.com/watch?v=' + esc(v.video_id) + '" target="_blank" rel="noopener">' + esc(v.title) + '</a>' +
                    '<div class="yt-channel">📺 ' + esc(v.channel_title) + ' · ' + esc((v.published_at || '').slice(0, 10)) + '</div>' +
                    '<div class="yt-metrics">' +
                        '<div>👁️ Visitas: <strong>' + fmtNum(v.view_count) + '</strong></div>' +
                        '<div>👥 Subs: <strong>' + fmtNum(v.subscriber_count) + '</strong></div>' +
                        '<div>👍 Likes: <strong>' + fmtNum(v.like_count) + '</strong></div>' +
                        '<div>💬 Coment.: <strong>' + fmtNum(v.comment_count) + '</strong></div>' +
                    '</div>' +
                '</div>' +
            '</article>';
        });
        grid.innerHTML = html;
    }

    function openConceptInGraph(concept) {
        document.getElementById('graph-search').value = concept;
        switchTab('graph');
    }

    function toggleGraphPol() {
        state.graphOnlyPolitical = !state.graphOnlyPolitical;
        document.getElementById('btn-graph-pol').classList.toggle('active', state.graphOnlyPolitical);
        loadGraph();
    }

    async function loadGraph() {
        const q = document.getElementById('graph-search').value.trim();
        let data;
        if (state.staticMode && state.sqlDB) {
            data = staticGetGraph(state.selectedDate || 'all', state.graphOnlyPolitical, q);
        } else {
            const url = '/api/graph?date=' + encodeURIComponent(state.selectedDate || 'all') +
                '&only_political=' + (state.graphOnlyPolitical ? '1' : '0') +
                '&q=' + encodeURIComponent(q);
            data = await fetch(url).then(r => r.json());
        }
        renderD3Graph(data.nodes || [], data.links || []);
    }

    function renderD3Graph(nodes, links) {
        const svg = d3.select('#d3-svg');
        svg.selectAll('*').remove();

        const box = document.getElementById('graph-box');
        const width = box.clientWidth || 800;
        const height = box.clientHeight || 560;

        svg.append('defs').append('marker')
            .attr('id', 'arrow')
            .attr('viewBox', '0 -5 10 10')
            .attr('refX', 20)
            .attr('refY', 0)
            .attr('markerWidth', 6)
            .attr('markerHeight', 6)
            .attr('orient', 'auto')
            .append('path')
            .attr('d', 'M0,-5L10,0L0,5')
            .attr('fill', '#fb923c');

        const g = svg.append('g');
        svg.call(d3.zoom().scaleExtent([0.2, 4]).on('zoom', e => g.attr('transform', e.transform)));

        const sim = d3.forceSimulation(nodes)
            .force('link', d3.forceLink(links).id(d => d.id).distance(140))
            .force('charge', d3.forceManyBody().strength(-320))
            .force('center', d3.forceCenter(width / 2, height / 2))
            .force('collide', d3.forceCollide().radius(d => Math.min(34, 12 + Math.sqrt(d.value) * 3)));

        const link = g.append('g').selectAll('line')
            .data(links)
            .enter().append('line')
            .attr('stroke', d => d.kind === 'gliner' ? '#fb923c' : '#475569')
            .attr('stroke-opacity', d => d.kind === 'gliner' ? 0.85 : 0.4)
            .attr('stroke-width', d => d.kind === 'gliner' ? 2.2 : 1.2)
            .attr('marker-end', d => d.kind === 'gliner' ? 'url(#arrow)' : null);

        const linkLabels = g.append('g').selectAll('text')
            .data(links.filter(l => l.kind === 'gliner'))
            .enter().append('text')
            .text(d => d.label)
            .attr('fill', '#fed7aa')
            .attr('font-size', '10px')
            .attr('text-anchor', 'middle');

        const node = g.append('g').selectAll('g')
            .data(nodes)
            .enter().append('g')
            .style('cursor', 'pointer')
            .on('click', (ev, d) => inspectGraphNode(d, links))
            .call(d3.drag()
                .on('start', (e, d) => { if (!e.active) sim.alphaTarget(0.3).restart(); d.fx = d.x; d.fy = d.y; })
                .on('drag', (e, d) => { d.fx = e.x; d.fy = e.y; })
                .on('end', (e, d) => { if (!e.active) sim.alphaTarget(0); d.fx = null; d.fy = null; }));

        node.append('circle')
            .attr('r', d => Math.min(26, Math.max(8, 5 + Math.sqrt(d.value) * 2.5)))
            .attr('fill', d => d.is_political ? '#facc15' : (d.type === 'REL' ? '#38bdf8' : '#2dd4bf'))
            .attr('stroke', '#0f1115')
            .attr('stroke-width', 1.5);

        node.append('text')
            .text(d => d.id)
            .attr('x', 14)
            .attr('y', 4)
            .attr('fill', '#e2e8f0')
            .attr('font-size', '12px')
            .attr('font-weight', d => d.is_political ? '700' : '500');

        sim.on('tick', () => {
            link.attr('x1', d => d.source.x).attr('y1', d => d.source.y)
                .attr('x2', d => d.target.x).attr('y2', d => d.target.y);
            linkLabels
                .attr('x', d => (d.source.x + d.target.x) / 2)
                .attr('y', d => (d.source.y + d.target.y) / 2 - 4);
            node.attr('transform', d => 'translate(' + d.x + ',' + d.y + ')');
        });
    }

    async function inspectGraphNode(node, links) {
        const sidebar = document.getElementById('graph-sidebar');
        sidebar.innerHTML = '<h3 style="margin-top:0;color:var(--gold);">' + esc(node.id) + '</h3>' +
            '<div style="margin-bottom:12px;"><button class="small primary" onclick="openConceptInYouTube(\'' + esc(node.id).replace(/&#39;/g, "\\'") + '\')">🎬 Buscar en Radar YouTube</button></div>' +
            '<div style="color:var(--muted);font-size:0.82rem;">Cargando relaciones y titulares...</div>';

        let relRes, tlRes;
        if (state.staticMode && state.sqlDB) {
            relRes = staticGetRelations('all', node.id);
            tlRes = staticGetTimeline('all', false, node.id);
        } else {
            [relRes, tlRes] = await Promise.all([
                fetch('/api/relations?date=all&concept=' + encodeURIComponent(node.id)).then(r => r.json()),
                fetch('/api/timeline?date=all&q=' + encodeURIComponent(node.id)).then(r => r.json())
            ]);
        }

        let html = '<h3 style="margin-top:0;color:var(--gold);">' + esc(node.id) + '</h3>' +
            '<div style="margin-bottom:12px;"><button class="small primary" onclick="openConceptInYouTube(\'' + esc(node.id).replace(/&#39;/g, "\\'") + '\')">🎬 Buscar en Radar YouTube</button></div>';

        const rels = relRes.relations || [];
        if (rels.length > 0) {
            html += '<h4 style="color:var(--teal);margin:10px 0 6px;">Relaciones GLiNER2</h4><div class="rel-list">';
            rels.slice(0, 12).forEach(r => {
                html += '<div class="rel-row"><span class="rel-ent">' + esc(r.head) + '</span> <span class="rel-edge">' + esc(r.relation) + '</span> <span class="rel-ent">' + esc(r.tail) + '</span></div>';
            });
            html += '</div>';
        }

        const concs = tlRes.concepts || [];
        if (concs.length > 0 && concs[0].samples) {
            html += '<h4 style="color:var(--teal);margin:12px 0 6px;">Titulares Relacionados</h4><ul class="headlines-list">';
            concs[0].samples.slice(0, 8).forEach(s => {
                html += '<li><a href="' + esc(s.url) + '" target="_blank">' + esc(s.title) + '</a></li>';
            });
            html += '</ul>';
        }

        sidebar.innerHTML = html;
    }

    initDashboard();
</script>
</body>
</html>`

	err := os.WriteFile("semantic_map.html", []byte(htmlContent), 0644)
	if err != nil {
		fmt.Printf("Error writing html: %v\n", err)
	} else {
		fmt.Println("Generated Aggregated Dashboard -> semantic_map.html (run '--serve' on :8085).")
	}

	if db.DB != nil {
		if manifest, err := db.ExportViewerAndChunks(db.DB, "news_viewer.db.gz", "data", 7); err != nil {
			fmt.Printf("Warning exporting viewer & chunks: %v\n", err)
		} else {
			fmt.Printf("Exported lightweight viewer -> news_viewer.db.gz (%.2f MB) + %d monthly chunks in data/\n",
				float64(manifest.ViewerBytes)/(1024*1024), len(manifest.Chunks))
		}
	}
}
