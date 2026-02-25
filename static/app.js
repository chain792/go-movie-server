const player = document.getElementById('player');
const gridEl = document.getElementById('grid');
const nowPlaying = document.getElementById('now-playing');
const breadcrumbEl = document.getElementById('breadcrumb');

// ── 再生位置の保存・復元 ─────────────────────────

let saveTimer = null;
player.addEventListener('timeupdate', () => {
  if (saveTimer) return;
  saveTimer = setTimeout(() => {
    if (player.src && player.currentTime > 0) {
      localStorage.setItem('pos:' + player.src, player.currentTime);
    }
    saveTimer = null;
  }, 5000);
});

player.addEventListener('loadedmetadata', () => {
  const savedTime = localStorage.getItem('pos:' + player.src);
  if (savedTime) {
    player.currentTime = parseFloat(savedTime);
  }
});

// ── 再生速度 ─────────────────────────────────────

const speedButtons = document.querySelectorAll('#speed-controls button');
speedButtons.forEach(button => {
  button.addEventListener('click', () => {
    player.playbackRate = parseFloat(button.dataset.rate);
    speedButtons.forEach(btn => btn.classList.remove('active'));
    button.classList.add('active');
  });
});

// ── キーボード操作 ───────────────────────────────

document.addEventListener('keydown', (e) => {
  if (!player.src) return;
  if (e.code === 'Space') {
    e.preventDefault();
    player.paused ? player.play() : player.pause();
  } else if (e.code === 'ArrowRight') {
    e.preventDefault();
    player.currentTime = Math.min(player.currentTime + 10, player.duration);
  } else if (e.code === 'ArrowLeft') {
    e.preventDefault();
    player.currentTime = Math.max(player.currentTime - 10, 0);
  }
});

// ── スワイプ操作 ─────────────────────────────────

let touchStartX = 0;
player.addEventListener('touchstart', (e) => {
  touchStartX = e.changedTouches[0].screenX;
});
player.addEventListener('touchend', (e) => {
  const diff = e.changedTouches[0].screenX - touchStartX;
  if (diff > 50) {
    player.currentTime = Math.min(player.currentTime + 10, player.duration);
  } else if (diff < -50) {
    player.currentTime = Math.max(player.currentTime - 10, 0);
  }
});

// ── ディレクトリ表示 ─────────────────────────────

function loadDir(path, pushHistory = true) {
  if (pushHistory) {
    history.pushState({ path }, '', '/ui?path=' + encodeURIComponent(path));
  }
  fetch('/?path=' + encodeURIComponent(path))
    .then(r => r.json())
    .then(entries => {
      gridEl.innerHTML = '';
      if (!entries || entries.length === 0) {
        gridEl.innerHTML = '<p style="color:#888">ファイルが見つかりません</p>';
        renderBreadcrumb(path);
        return;
      }
      entries.forEach(entry => {
        if (entry.type === 'dir') {
          gridEl.appendChild(createFolderCard(entry));
        } else {
          gridEl.appendChild(createVideoCard(entry));
        }
      });
      renderBreadcrumb(path);
    });
}

function createFolderCard(entry) {
  const div = document.createElement('div');
  div.className = 'folder-card';

  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("class", "folder-icon");
  const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
  path.setAttribute("d", "M10 4H4c-1.1 0-1.99.9-1.99 2L2 18c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2h-8l-2-2z");
  svg.appendChild(path);

  const title = document.createElement('div');
  title.className = 'card-title';
  title.textContent = entry.name;

  div.appendChild(svg);
  div.appendChild(title);
  div.onclick = () => loadDir(entry.path);
  return div;
}

// 生成するHTML:
//   <div class="card">
//     <img src="{thumb_url}" loading="lazy">
//     <div class="card-title">{name}</div>
//   </div>
function createVideoCard(entry) {
  const card = document.createElement('div');
  card.className = 'card';
  const img = document.createElement('img');
  img.src = entry.thumb_url;
  img.alt = entry.name;
  img.loading = 'lazy';
  const title = document.createElement('div');
  title.className = 'card-title';
  title.textContent = entry.name;
  card.appendChild(img);
  card.appendChild(title);
  card.onclick = () => {
    document.querySelectorAll('.card').forEach(c => c.classList.remove('active'));
    card.classList.add('active');
    player.src = entry.url;
    player.play();
    nowPlaying.textContent = entry.path;
    player.scrollIntoView({ behavior: 'smooth' });
  };
  return card;
}

// ── パンくずリスト ───────────────────────────────

// 生成するHTML:
//   <span class="clickable" onclick="loadDir(...)">🏠 ホーム</span> <span class="separator">›</span> <span class="current">現在のフォルダ</span>
function renderBreadcrumb(path) {
  breadcrumbEl.innerHTML = '';
  const parts = path.split('/').filter(p => p !== '');
  let currentPath = '';
  const segments = [{ name: 'トップ', path: '' }];
  parts.forEach(part => {
    currentPath = currentPath ? currentPath + '/' + part : part;
    segments.push({ name: part, path: currentPath });
  });
  segments.forEach((seg, i) => {
    const span = document.createElement('span');
    span.textContent = seg.name;
    if (i < segments.length - 1) {
      span.className = 'clickable';
      span.onclick = () => loadDir(seg.path);
    } else {
      span.className = 'current';
    }
    breadcrumbEl.appendChild(span);

    if (i < segments.length - 1) {
      const sep = document.createElement('span');
      sep.className = 'separator';
      sep.textContent = '›';
      breadcrumbEl.appendChild(sep);
    }
  });
}

// ── ブラウザ履歴 ─────────────────────────────────

window.addEventListener('popstate', (e) => {
  loadDir(e.state?.path ?? '', false);
});

// ── 初期表示 ─────────────────────────────────────

const initPath = new URLSearchParams(location.search).get('path') ?? '';
loadDir(initPath, false);
