// StreamPulse Main App Controller
document.addEventListener('DOMContentLoaded', () => {
  const player = new StreamPlayer();

  const uploadModal = document.getElementById('upload-modal');
  const openUploadBtn = document.getElementById('open-upload-btn');
  const closeUploadBtn = document.getElementById('close-upload');
  const dropzone = document.getElementById('dropzone');
  const fileInput = document.getElementById('file-input');
  const quickUploadBtn = document.getElementById('quick-upload-hero');
  const playHeroBtn = document.getElementById('play-hero-btn');
  const uploadStatus = document.getElementById('upload-status');
  const progressBar = document.getElementById('upload-progress-bar');
  const trendingGrid = document.getElementById('trending-grid');

  // Navbar scroll background effect
  window.addEventListener('scroll', () => {
    const navbar = document.querySelector('.navbar');
    if (window.scrollY > 50) {
      navbar.classList.add('scrolled');
    } else {
      navbar.classList.remove('scrolled');
    }
  });

  // Modal Toggles
  openUploadBtn.addEventListener('click', () => uploadModal.classList.add('open'));
  closeUploadBtn.addEventListener('click', () => uploadModal.classList.remove('open'));

  dropzone.addEventListener('click', () => fileInput.click());

  fileInput.addEventListener('change', (e) => {
    if (e.target.files.length > 0) {
      handleUpload(e.target.files[0]);
    }
  });

  // Quick Upload Default Asset (assets/vim.mp4)
  quickUploadBtn.addEventListener('click', async () => {
    uploadModal.classList.add('open');
    uploadStatus.style.color = '#ffffff';
    uploadStatus.textContent = '⏳ Fetching default asset assets/vim.mp4...';
    progressBar.style.width = '25%';

    try {
      const blob = await API.fetchDefaultVideoBlob();
      const file = new File([blob], 'vim.mp4', { type: 'video/mp4' });
      await handleUpload(file);
    } catch (e) {
      uploadStatus.style.color = '#e50914';
      uploadStatus.textContent = `❌ ${e.message}`;
    }
  });

  playHeroBtn.addEventListener('click', () => {
    player.loadStream('sample_demo', 'HTTP/3 HLS Streaming Demo');
  });

  async function handleUpload(file) {
    uploadStatus.style.color = '#ffffff';
    uploadStatus.textContent = `⏳ Uploading ${file.name} to Ingestion Microservice...`;
    progressBar.style.width = '50%';

    try {
      const result = await API.uploadVideo(file);
      progressBar.style.width = '100%';
      uploadStatus.style.color = '#46d369';
      uploadStatus.textContent = `✅ Transcoder Worker is building HLS streams for ${result.video_id}...`;

      setTimeout(() => {
        uploadModal.classList.remove('open');
        progressBar.style.width = '0%';
        player.loadStream(result.video_id, result.filename);
        loadCatalog();
      }, 2500);
    } catch (err) {
      uploadStatus.style.color = '#e50914';
      uploadStatus.textContent = `❌ ${err.message}`;
    }
  }

  // Load Video Catalog & Recommendations
  async function loadCatalog() {
    const items = await API.getRecommendations();
    trendingGrid.innerHTML = '';

    if (items.length === 0) {
      // Seed default sample item
      items.push({
        video_id: 'sample_demo',
        title: 'HTTP/3 HLS Streaming Demo',
        views: 1520,
        score: 9.8,
        thumbnail: '/assets/thumbnails/hero.jpg'
      });
    }

    items.forEach(item => {
      const card = document.createElement('div');
      card.className = 'card';
      card.innerHTML = `
        <img class="card-thumb" src="${item.thumbnail || '/assets/thumbnails/hero.jpg'}" alt="${item.title}">
        <div class="card-body">
          <div class="card-title">${item.title}</div>
          <div class="card-info">
            <span>${item.views || 1} views</span>
            <span style="color: #46d369; font-weight: 700;">★ ${item.score || 9.5}</span>
          </div>
        </div>
      `;
      card.addEventListener('click', () => {
        player.loadStream(item.video_id, item.title);
      });
      trendingGrid.appendChild(card);
    });
  }

  loadCatalog();
});
