<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Platillo — Mockups</title>
<link href="https://fonts.googleapis.com/css2?family=DM+Sans:wght@400;500;600&family=DM+Mono:wght@400;500&display=swap" rel="stylesheet">
<style>
  :root {
    --brand: #D85A30;
    --brand-light: #FAEEDA;
    --green: #1D9E75;
    --blue: #378ADD;
    --purple: #7F77DD;
    --bg: #F7F6F2;
    --surface: #FFFFFF;
    --border: #E5E3DC;
    --text-primary: #1A1A18;
    --text-secondary: #6B6A63;
    --text-tertiary: #A8A79F;
    --tag-green-bg: #EAF3DE; --tag-green: #3B6D11;
    --tag-blue-bg: #E6F1FB; --tag-blue: #185FA5;
    --tag-amber-bg: #FAEEDA; --tag-amber: #854F0B;
  }

  * { box-sizing: border-box; margin: 0; padding: 0; }

  body {
    font-family: 'DM Sans', sans-serif;
    background: var(--bg);
    color: var(--text-primary);
    min-height: 100vh;
  }

  header {
    padding: 40px 40px 0;
    display: flex;
    align-items: baseline;
    gap: 16px;
  }
  .logo { font-size: 28px; font-weight: 600; color: var(--brand); letter-spacing: -0.5px; }
  .logo-sub { font-size: 14px; color: var(--text-secondary); }

  .screens-wrapper {
    display: flex;
    gap: 24px;
    padding: 40px;
    overflow-x: auto;
    align-items: flex-start;
  }

  .screen-col { display: flex; flex-direction: column; gap: 8px; flex-shrink: 0; }
  .screen-label {
    font-size: 11px;
    font-weight: 500;
    color: var(--text-secondary);
    letter-spacing: 0.06em;
    text-transform: uppercase;
    padding: 0 4px;
  }

  /* PHONE SHELL */
  .phone {
    width: 260px;
    background: var(--surface);
    border-radius: 32px;
    border: 1.5px solid var(--border);
    overflow: hidden;
    box-shadow: 0 8px 32px rgba(0,0,0,0.08), 0 2px 8px rgba(0,0,0,0.04);
    position: relative;
  }
  .phone::before {
    content: '';
    position: absolute;
    top: 10px;
    left: 50%;
    transform: translateX(-50%);
    width: 60px;
    height: 4px;
    background: var(--border);
    border-radius: 2px;
    z-index: 10;
  }

  .status-bar {
    height: 36px;
    padding: 18px 16px 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .status-time { font-size: 11px; font-weight: 600; font-family: 'DM Mono', monospace; }
  .status-icons { font-size: 10px; color: var(--text-secondary); }

  /* TOP BAR */
  .topbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 6px 14px 8px;
    border-bottom: 1px solid var(--border);
  }
  .topbar-title { font-size: 15px; font-weight: 600; letter-spacing: -0.3px; }
  .topbar-icons { display: flex; gap: 6px; }
  .icon-btn {
    width: 26px; height: 26px;
    border-radius: 50%;
    background: var(--bg);
    display: flex; align-items: center; justify-content: center;
    font-size: 12px;
  }

  /* STORIES */
  .stories {
    display: flex;
    gap: 10px;
    padding: 10px 12px;
    border-bottom: 1px solid var(--border);
    overflow: hidden;
  }
  .story { display: flex; flex-direction: column; align-items: center; gap: 3px; flex-shrink: 0; }
  .story-ring {
    width: 42px; height: 42px;
    border-radius: 50%;
    border: 2px solid var(--brand);
    padding: 2px;
  }
  .story-avatar {
    width: 100%; height: 100%;
    border-radius: 50%;
    display: flex; align-items: center; justify-content: center;
    font-size: 11px; font-weight: 600; color: white;
  }
  .story-name { font-size: 9px; color: var(--text-secondary); }

  /* FEED CARD */
  .feed-card { border-bottom: 1px solid var(--border); }
  .feed-header { display: flex; align-items: center; gap: 8px; padding: 8px 12px 6px; }
  .feed-avatar {
    width: 28px; height: 28px;
    border-radius: 50%;
    display: flex; align-items: center; justify-content: center;
    font-size: 10px; font-weight: 600; color: white; flex-shrink: 0;
  }
  .feed-user { font-size: 12px; font-weight: 600; }
  .feed-time { font-size: 10px; color: var(--text-tertiary); }
  .feed-img {
    width: 100%; height: 140px;
    background: linear-gradient(135deg, #F0EDE5 0%, #E8E4DA 100%);
    display: flex; align-items: center; justify-content: center;
    font-size: 48px;
  }
  .feed-actions {
    display: flex; gap: 12px;
    padding: 7px 12px 4px;
  }
  .action { font-size: 11px; color: var(--text-secondary); display: flex; align-items: center; gap: 3px; }
  .action.liked { color: #E84444; }
  .feed-title { font-size: 12px; font-weight: 600; padding: 0 12px 5px; }
  .feed-tags { display: flex; gap: 4px; padding: 0 12px 8px; flex-wrap: wrap; }
  .tag {
    font-size: 9px; font-weight: 500;
    padding: 2px 7px;
    border-radius: 20px;
  }
  .tag-g { background: var(--tag-green-bg); color: var(--tag-green); }
  .tag-b { background: var(--tag-blue-bg); color: var(--tag-blue); }
  .tag-a { background: var(--tag-amber-bg); color: var(--tag-amber); }

  /* SEARCH */
  .search-bar {
    margin: 8px 12px;
    display: flex; align-items: center; gap: 6px;
    background: var(--bg);
    border-radius: 10px;
    padding: 7px 10px;
    border: 1px solid var(--border);
  }
  .search-placeholder { font-size: 11px; color: var(--text-tertiary); }
  .filter-row { display: flex; gap: 6px; padding: 0 12px 8px; overflow: hidden; }
  .chip {
    font-size: 10px; font-weight: 500;
    padding: 3px 10px;
    border-radius: 20px;
    border: 1px solid var(--border);
    color: var(--text-secondary);
    white-space: nowrap; flex-shrink: 0;
    background: var(--surface);
  }
  .chip.active { background: var(--brand); color: white; border-color: var(--brand); }

  .section-head {
    font-size: 10px; font-weight: 600;
    color: var(--text-secondary);
    letter-spacing: 0.04em;
    padding: 6px 12px 6px;
    text-transform: uppercase;
  }
  .ing-chips { display: flex; gap: 5px; padding: 0 12px 8px; flex-wrap: wrap; }
  .ing-chip {
    font-size: 10px; font-weight: 500;
    padding: 3px 8px;
    border-radius: 20px;
    background: var(--tag-blue-bg); color: var(--tag-blue);
  }
  .ing-add {
    font-size: 10px;
    padding: 3px 8px;
    border-radius: 20px;
    border: 1px dashed var(--border);
    color: var(--text-tertiary);
  }
  .results-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 6px; padding: 0 12px 8px; }
  .result-card { border-radius: 10px; border: 1px solid var(--border); overflow: hidden; background: var(--surface); }
  .result-img {
    height: 58px;
    background: linear-gradient(135deg, #F0EDE5, #E8E4DA);
    display: flex; align-items: center; justify-content: center;
    font-size: 24px;
  }
  .result-info { padding: 5px 7px; }
  .result-name { font-size: 10px; font-weight: 600; }
  .result-meta { font-size: 9px; color: var(--text-secondary); }

  /* CREATE */
  .create-form { padding: 8px 12px; }
  .photo-drop {
    width: 100%; height: 80px;
    border: 1.5px dashed var(--border);
    border-radius: 12px;
    display: flex; align-items: center; justify-content: center;
    flex-direction: column; gap: 3px;
    margin-bottom: 10px;
    background: var(--bg);
  }
  .photo-drop-text { font-size: 10px; color: var(--text-tertiary); }
  .form-label { font-size: 10px; font-weight: 500; color: var(--text-secondary); margin-bottom: 3px; }
  .form-field {
    width: 100%;
    background: var(--bg);
    border: 1px solid var(--border);
    border-radius: 8px;
    padding: 6px 9px;
    font-size: 11px;
    color: var(--text-primary);
    margin-bottom: 8px;
    font-family: 'DM Sans', sans-serif;
  }
  .ai-badge {
    display: flex; align-items: flex-start; gap: 6px;
    background: var(--brand-light);
    border-radius: 8px;
    padding: 6px 8px;
    margin-bottom: 8px;
  }
  .ai-icon { font-size: 12px; flex-shrink: 0; margin-top: 1px; }
  .ai-text { font-size: 10px; color: var(--tag-amber); line-height: 1.4; }
  .submit-btn {
    width: 100%;
    background: var(--brand);
    color: white;
    border: none;
    border-radius: 10px;
    padding: 9px;
    font-size: 12px;
    font-weight: 600;
    font-family: 'DM Sans', sans-serif;
    cursor: pointer;
  }

  /* PROFILE */
  .profile-header { padding: 12px; }
  .profile-top { display: flex; align-items: center; gap: 12px; margin-bottom: 10px; }
  .profile-avatar {
    width: 52px; height: 52px;
    border-radius: 50%;
    background: var(--brand);
    display: flex; align-items: center; justify-content: center;
    font-size: 18px; font-weight: 600; color: white; flex-shrink: 0;
  }
  .profile-stats { display: flex; gap: 14px; flex: 1; justify-content: center; }
  .stat { display: flex; flex-direction: column; align-items: center; gap: 1px; }
  .stat-num { font-size: 14px; font-weight: 700; }
  .stat-label { font-size: 9px; color: var(--text-secondary); }
  .profile-name { font-size: 13px; font-weight: 700; margin-bottom: 2px; }
  .profile-bio { font-size: 10px; color: var(--text-secondary); margin-bottom: 8px; line-height: 1.4; }
  .follow-btn {
    width: 100%;
    border: 1.5px solid var(--border);
    border-radius: 8px;
    padding: 6px;
    font-size: 11px;
    font-weight: 600;
    color: var(--text-primary);
    background: var(--surface);
    cursor: pointer;
    font-family: 'DM Sans', sans-serif;
  }
  .profile-grid { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 1.5px; }
  .profile-cell {
    aspect-ratio: 1;
    background: linear-gradient(135deg, #F0EDE5, #E8E4DA);
    display: flex; align-items: center; justify-content: center;
    font-size: 24px;
  }

  /* TAB BAR */
  .tabbar {
    display: flex;
    border-top: 1px solid var(--border);
    padding: 6px 0 8px;
    background: var(--surface);
  }
  .tab { flex: 1; display: flex; flex-direction: column; align-items: center; gap: 2px; }
  .tab-icon { font-size: 15px; }
  .tab-label { font-size: 8px; color: var(--text-tertiary); font-weight: 500; }
  .tab.active .tab-label { color: var(--brand); }

  /* LEGEND */
  .legend {
    padding: 0 40px 40px;
    display: flex;
    gap: 32px;
    flex-wrap: wrap;
  }
  .legend-item { display: flex; flex-direction: column; gap: 4px; }
  .legend-title { font-size: 11px; font-weight: 600; color: var(--text-secondary); text-transform: uppercase; letter-spacing: 0.05em; }
  .legend-text { font-size: 12px; color: var(--text-primary); max-width: 200px; line-height: 1.5; }
</style>
</head>
<body>

<header>
  <div class="logo">platillo</div>
  <div class="logo-sub">Mockups v1 — Referencia de diseño</div>
</header>

<div class="screens-wrapper">

  <!-- SCREEN 1: FEED -->
  <div class="screen-col">
    <div class="screen-label">01 — Feed principal</div>
    <div class="phone">
      <div class="status-bar">
        <span class="status-time">9:41</span>
        <span class="status-icons">●●● ▮</span>
      </div>
      <div class="topbar">
        <span class="topbar-title">platillo</span>
        <div class="topbar-icons">
          <div class="icon-btn">♡</div>
          <div class="icon-btn">✉</div>
        </div>
      </div>
      <div class="stories">
        <div class="story">
          <div class="story-ring"><div class="story-avatar" style="background:var(--brand)">Tú</div></div>
          <span class="story-name">tu historia</span>
        </div>
        <div class="story">
          <div class="story-ring"><div class="story-avatar" style="background:var(--green)">MR</div></div>
          <span class="story-name">María</span>
        </div>
        <div class="story">
          <div class="story-ring"><div class="story-avatar" style="background:var(--blue)">JP</div></div>
          <span class="story-name">Juan</span>
        </div>
        <div class="story">
          <div class="story-ring"><div class="story-avatar" style="background:var(--purple)">CA</div></div>
          <span class="story-name">Carla</span>
        </div>
      </div>
      <div class="feed-card">
        <div class="feed-header">
          <div class="feed-avatar" style="background:var(--green)">MR</div>
          <div style="flex:1">
            <div class="feed-user">María Rodríguez</div>
            <div class="feed-time">hace 2 horas</div>
          </div>
          <div style="font-size:14px;color:var(--text-tertiary)">⋯</div>
        </div>
        <div class="feed-img">🥗</div>
        <div class="feed-actions">
          <div class="action liked">♥ 142</div>
          <div class="action">💬 18</div>
          <div class="action">⭐ 4.8</div>
          <div class="action" style="margin-left:auto">⊕</div>
        </div>
        <div class="feed-title">Ensalada mediterránea con garbanzos</div>
        <div class="feed-tags">
          <span class="tag tag-g">Vegano</span>
          <span class="tag tag-b">Sin gluten</span>
          <span class="tag tag-a">30 min</span>
        </div>
      </div>
      <div class="feed-card" style="border-bottom:none">
        <div class="feed-header">
          <div class="feed-avatar" style="background:var(--blue)">JP</div>
          <div style="flex:1">
            <div class="feed-user">Juan Pérez</div>
            <div class="feed-time">hace 5 horas</div>
          </div>
          <div style="font-size:14px;color:var(--text-tertiary)">⋯</div>
        </div>
        <div class="feed-img">🍝</div>
        <div class="feed-actions">
          <div class="action">♡ 89</div>
          <div class="action">💬 7</div>
          <div class="action">⭐ 4.5</div>
        </div>
        <div class="feed-title">Pasta al pesto con tomates cherry</div>
        <div class="feed-tags">
          <span class="tag tag-a">Vegetariano</span>
          <span class="tag tag-a">25 min</span>
        </div>
      </div>
      <div class="tabbar">
        <div class="tab active"><div class="tab-icon">⊞</div><div class="tab-label" style="color:var(--brand)">inicio</div></div>
        <div class="tab"><div class="tab-icon">⌕</div><div class="tab-label">buscar</div></div>
        <div class="tab"><div class="tab-icon">⊕</div><div class="tab-label">crear</div></div>
        <div class="tab"><div class="tab-icon">♡</div><div class="tab-label">guardados</div></div>
        <div class="tab"><div class="tab-icon">○</div><div class="tab-label">perfil</div></div>
      </div>
    </div>
  </div>

  <!-- SCREEN 2: SEARCH -->
  <div class="screen-col">
    <div class="screen-label">02 — Búsqueda + filtros</div>
    <div class="phone">
      <div class="status-bar">
        <span class="status-time">9:41</span>
        <span class="status-icons">●●● ▮</span>
      </div>
      <div class="topbar"><span class="topbar-title">buscar</span></div>
      <div class="search-bar">
        <span style="font-size:13px;color:var(--text-tertiary)">⌕</span>
        <span class="search-placeholder">ingredientes, platos, usuarios...</span>
      </div>
      <div class="filter-row">
        <span class="chip active">Todos</span>
        <span class="chip">Vegano</span>
        <span class="chip">Sin gluten</span>
        <span class="chip">Rápido</span>
      </div>
      <div class="section-head">¿Qué tienes en casa?</div>
      <div class="ing-chips">
        <span class="ing-chip">🥚 huevo</span>
        <span class="ing-chip">🧀 queso</span>
        <span class="ing-chip">🍅 tomate</span>
        <span class="ing-add">+ agregar</span>
      </div>
      <div class="section-head">Platos que puedes hacer</div>
      <div class="results-grid">
        <div class="result-card">
          <div class="result-img">🍳</div>
          <div class="result-info">
            <div class="result-name">Tortilla española</div>
            <div class="result-meta">⭐ 4.9 · 20 min</div>
          </div>
        </div>
        <div class="result-card">
          <div class="result-img">🥚</div>
          <div class="result-info">
            <div class="result-name">Huevos shakshuka</div>
            <div class="result-meta">⭐ 4.7 · 25 min</div>
          </div>
        </div>
        <div class="result-card">
          <div class="result-img">🧆</div>
          <div class="result-info">
            <div class="result-name">Frittata veggie</div>
            <div class="result-meta">⭐ 4.6 · 30 min</div>
          </div>
        </div>
        <div class="result-card">
          <div class="result-img">🫔</div>
          <div class="result-info">
            <div class="result-name">Wrap de queso</div>
            <div class="result-meta">⭐ 4.5 · 10 min</div>
          </div>
        </div>
      </div>
      <div class="tabbar">
        <div class="tab"><div class="tab-icon">⊞</div><div class="tab-label">inicio</div></div>
        <div class="tab active"><div class="tab-icon">⌕</div><div class="tab-label" style="color:var(--brand)">buscar</div></div>
        <div class="tab"><div class="tab-icon">⊕</div><div class="tab-label">crear</div></div>
        <div class="tab"><div class="tab-icon">♡</div><div class="tab-label">guardados</div></div>
        <div class="tab"><div class="tab-icon">○</div><div class="tab-label">perfil</div></div>
      </div>
    </div>
  </div>

  <!-- SCREEN 3: CREATE -->
  <div class="screen-col">
    <div class="screen-label">03 — Crear plato</div>
    <div class="phone">
      <div class="status-bar">
        <span class="status-time">9:41</span>
        <span class="status-icons">●●● ▮</span>
      </div>
      <div class="topbar">
        <span class="topbar-title">nuevo plato</span>
        <span style="font-size:12px;color:var(--brand);font-weight:600">publicar</span>
      </div>
      <div class="create-form">
        <div class="photo-drop">
          <div style="font-size:22px">📷</div>
          <div class="photo-drop-text">agregar foto del plato</div>
        </div>
        <div class="form-label">nombre del plato</div>
        <div class="form-field">Tortilla española clásica</div>
        <div class="form-label">ingredientes</div>
        <div class="ing-chips" style="margin-bottom:8px">
          <span class="ing-chip">huevo</span>
          <span class="ing-chip">papa</span>
          <span class="ing-chip">cebolla</span>
          <span class="ing-chip">aceite</span>
          <span class="ing-add">+ agregar</span>
        </div>
        <div class="ai-badge">
          <span class="ai-icon">✦</span>
          <span class="ai-text">Claude detectó: Sin gluten · Vegetariano · ~20 min · Económico</span>
        </div>
        <div class="form-label">preparación</div>
        <div class="form-field" style="height:42px">Pelar y cortar las papas en láminas...</div>
        <button class="submit-btn">Publicar plato</button>
      </div>
      <div class="tabbar">
        <div class="tab"><div class="tab-icon">⊞</div><div class="tab-label">inicio</div></div>
        <div class="tab"><div class="tab-icon">⌕</div><div class="tab-label">buscar</div></div>
        <div class="tab active"><div class="tab-icon">⊕</div><div class="tab-label" style="color:var(--brand)">crear</div></div>
        <div class="tab"><div class="tab-icon">♡</div><div class="tab-label">guardados</div></div>
        <div class="tab"><div class="tab-icon">○</div><div class="tab-label">perfil</div></div>
      </div>
    </div>
  </div>

  <!-- SCREEN 4: PROFILE -->
  <div class="screen-col">
    <div class="screen-label">04 — Perfil de usuario</div>
    <div class="phone">
      <div class="status-bar">
        <span class="status-time">9:41</span>
        <span class="status-icons">●●● ▮</span>
      </div>
      <div class="topbar">
        <span class="topbar-title">María Rodríguez</span>
        <div class="icon-btn">⋯</div>
      </div>
      <div class="profile-header">
        <div class="profile-top">
          <div class="profile-avatar">MR</div>
          <div class="profile-stats">
            <div class="stat"><span class="stat-num">48</span><span class="stat-label">platos</span></div>
            <div class="stat"><span class="stat-num">1.2k</span><span class="stat-label">seguidores</span></div>
            <div class="stat"><span class="stat-num">340</span><span class="stat-label">siguiendo</span></div>
          </div>
        </div>
        <div class="profile-name">María Rodríguez</div>
        <div class="profile-bio">Cocinera casera · especialista en cocina mediterránea 🫒</div>
        <button class="follow-btn">Seguir</button>
      </div>
      <div class="profile-grid">
        <div class="profile-cell">🥗</div>
        <div class="profile-cell">🍝</div>
        <div class="profile-cell">🥘</div>
        <div class="profile-cell">🫔</div>
        <div class="profile-cell">🥚</div>
        <div class="profile-cell">🍲</div>
        <div class="profile-cell">🥙</div>
        <div class="profile-cell">🍜</div>
        <div class="profile-cell">🥗</div>
      </div>
      <div class="tabbar">
        <div class="tab"><div class="tab-icon">⊞</div><div class="tab-label">inicio</div></div>
        <div class="tab"><div class="tab-icon">⌕</div><div class="tab-label">buscar</div></div>
        <div class="tab"><div class="tab-icon">⊕</div><div class="tab-label">crear</div></div>
        <div class="tab"><div class="tab-icon">♡</div><div class="tab-label">guardados</div></div>
        <div class="tab active"><div class="tab-icon">○</div><div class="tab-label" style="color:var(--brand)">perfil</div></div>
      </div>
    </div>
  </div>

</div>

<div class="legend">
  <div class="legend-item">
    <div class="legend-title">Color primario</div>
    <div class="legend-text" style="display:flex;align-items:center;gap:8px"><span style="width:16px;height:16px;border-radius:4px;background:#D85A30;display:inline-block"></span>#D85A30</div>
  </div>
  <div class="legend-item">
    <div class="legend-title">Diferenciador clave</div>
    <div class="legend-text">Sección "¿Qué tengo en casa?" en búsqueda — filtro por ingredientes disponibles</div>
  </div>
  <div class="legend-item">
    <div class="legend-title">IA integrada</div>
    <div class="legend-text">Claude auto-detecta tags (vegano, sin gluten, tiempo) al crear un plato</div>
  </div>
  <div class="legend-item">
    <div class="legend-title">Stack</div>
    <div class="legend-text">React Native · Go (Gin) · PostgreSQL · Claude API · Cloudinary</div>
  </div>
</div>

</body>
</html>