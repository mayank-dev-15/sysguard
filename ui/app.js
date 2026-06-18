(function () {
  'use strict';

  let cpuHistory = [];

  const AGENT_LABELS = ['---', '--', '-', ''];

  function fmtBytes(b) {
    if (b === 0) return '0 B';
    const u = ['B', 'KB', 'MB', 'GB'];
    const i = Math.min(Math.floor(Math.log10(b) / 3), 3);
    return (b / Math.pow(1000, i)).toFixed(1) + ' ' + u[i];
  }

  function drawGauge(canvas, percent, label, color) {
    const ctx = canvas.getContext('2d');
    const w = canvas.width, h = canvas.height;
    const cx = w/2, cy = h/2, r = 72, lw = 12;

    ctx.clearRect(0, 0, w, h);

    // bg arc
    ctx.beginPath();
    ctx.arc(cx, cy, r, 0.75 * Math.PI, 2.25 * Math.PI);
    ctx.strokeStyle = '#21262d';
    ctx.lineWidth = lw;
    ctx.lineCap = 'round';
    ctx.stroke();

    // value arc
    const a = (percent / 100) * 1.5 * Math.PI;
    ctx.beginPath();
    ctx.arc(cx, cy, r, 0.75 * Math.PI, 0.75 * Math.PI + a);
    ctx.strokeStyle = color;
    ctx.lineWidth = lw;
    ctx.lineCap = 'round';
    ctx.stroke();

    // label
    ctx.fillStyle = '#c9d1d9';
    ctx.font = 'bold 28px system-ui';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.fillText(percent.toFixed(1) + '%', cx, cy - 8);

    ctx.font = '11px system-ui';
    ctx.fillStyle = '#8b949e';
    ctx.fillText(label, cx, cy + 20);
  }

  function drawChart(canvas, data, maxPoints) {
    const ctx = canvas.getContext('2d');
    const w = canvas.width, h = canvas.height;
    ctx.clearRect(0, 0, w, h);

    if (!data || data.length < 2) {
      ctx.fillStyle = '#8b949e';
      ctx.font = '14px system-ui';
      ctx.textAlign = 'center';
      ctx.fillText('awaiting data...', w/2, h/2);
      return;
    }

    const slice = data.slice(-maxPoints);
    const pad = { top: 10, bottom: 20, left: 40, right: 10 };
    const pw = w - pad.left - pad.right;
    const ph = h - pad.top - pad.bottom;

    const maxVal = Math.max(100, ...slice.map(d => d)) * 1.1;
    const minVal = 0;

    // grid
    ctx.strokeStyle = '#21262d';
    ctx.lineWidth = 1;
    for (let i = 0; i <= 4; i++) {
      const y = pad.top + (ph * i / 4);
      ctx.beginPath();
      ctx.moveTo(pad.left, y);
      ctx.lineTo(w - pad.right, y);
      ctx.stroke();
    }

    // line
    ctx.beginPath();
    ctx.strokeStyle = '#58a6ff';
    ctx.lineWidth = 2;
    for (let i = 0; i < slice.length; i++) {
      const x = pad.left + (i / (slice.length - 1)) * pw;
      const y = pad.top + ph - ((slice[i] - minVal) / (maxVal - minVal)) * ph;
      i === 0 ? ctx.moveTo(x, y) : ctx.lineTo(x, y);
    }
    ctx.stroke();

    // fill
    ctx.lineTo(pad.left + pw, pad.top + ph);
    ctx.lineTo(pad.left, pad.top + ph);
    ctx.closePath();
    ctx.fillStyle = 'rgba(88,166,255,0.1)';
    ctx.fill();

    // y axis labels
    ctx.fillStyle = '#8b949e';
    ctx.font = '10px system-ui';
    ctx.textAlign = 'right';
    for (let i = 0; i <= 4; i++) {
      const val = minVal + (maxVal - minVal) * (1 - i / 4);
      const y = pad.top + (ph * i / 4);
      ctx.fillText(val.toFixed(0) + '%', pad.left - 4, y + 4);
    }
  }

  function updateDashboard(data) {
    const ts = data.timestamp || '';
    document.getElementById('lastUpdate').textContent =
      new Date().toLocaleTimeString() + ' | ' + (data.hostname || '');

    // gauges
    if (data.cpu) {
      drawGauge(
        document.getElementById('gaugeCpu'),
        data.cpu.usage_percent || 0,
        data.cpu.cores + ' cores',
        data.cpu.usage_percent > 80 ? '#f85149' : data.cpu.usage_percent > 60 ? '#d29922' : '#2ea043'
      );
      cpuHistory.push(data.cpu.usage_percent);
      if (cpuHistory.length > 120) cpuHistory.shift();
      drawChart(document.getElementById('cpuChart'), cpuHistory, 60);
    }
    if (data.memory) {
      drawGauge(
        document.getElementById('gaugeMem'),
        data.memory.percent || 0,
        (data.memory.used_gb || 0).toFixed(1) + ' / ' + (data.memory.total_gb || 0).toFixed(1) + ' GB',
        data.memory.percent > 80 ? '#f85149' : data.memory.percent > 60 ? '#d29922' : '#2ea043'
      );
    }
    if (data.disks && data.disks.length > 0) {
      const disk = data.disks[0];
      drawGauge(
        document.getElementById('gaugeDisk'),
        disk.percent || 0,
        (disk.used_gb || 0).toFixed(1) + ' / ' + (disk.total_gb || 0).toFixed(1) + ' GB',
        disk.percent > 80 ? '#f85149' : disk.percent > 60 ? '#d29922' : '#2ea043'
      );
    }
    if (data.network) {
      const rx = data.network.rx_bytes || 0;
      const tx = data.network.tx_bytes || 0;
      const total = rx + tx;
      const maxNet = 1024 * 1024 * 1024; // 1GB reference
      const pct = Math.min(100, (total / maxNet) * 100);
      drawGauge(
        document.getElementById('gaugeNet'),
        pct,
        'RX ' + fmtBytes(rx) + ' TX ' + fmtBytes(tx),
        '#58a6ff'
      );
    }

    // process table
    if (data.processes) {
      const sorted = data.processes
        .sort((a, b) => (b.cpu || 0) - (a.cpu || 0))
        .slice(0, 20);
      const tbody = document.getElementById('processBody');
      tbody.innerHTML = sorted.map(p =>
        '<tr><td>' + esc(p.name) + '</td><td>' + p.pid + '</td><td>' +
          (p.cpu || 0).toFixed(1) + '</td><td>' + (p.memory_mb || 0).toFixed(1) + ' MB</td></tr>'
      ).join('');
    }
  }

  function esc(s) { return String(s).replace(/[&<>"']/g, function(m) {
    return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[m];
  })}

  function fetchLatest() {
    fetch('/api/metrics/latest')
      .then(function(r) { return r.ok ? r.json() : null })
      .then(function(data) {
        if (!data) return;
        if (data['unknown']) data = data['unknown'];
        else if (typeof data === 'object' && !data.hostname) {
          var keys = Object.keys(data);
          if (keys.length > 0) data = data[keys[0]];
        }
        if (data && data.hostname) updateDashboard(data);
      })
      .catch(function() {});
  }

  function fetchAlerts() {
    fetch('/api/alerts?limit=20')
      .then(function(r) { return r.ok ? r.json() : [] })
      .then(function(alerts) {
        var el = document.getElementById('alertList');
        if (!alerts || alerts.length === 0) {
          el.innerHTML = '<div class="alert-item" style="color:#8b949e">No alerts</div>';
          return;
        }
        el.innerHTML = alerts.slice().reverse().map(function(a) {
          return '<div class="alert-item' + (a.severity === 'critical' ? ' critical' : '') + '">' +
            '<div class="alert-time">' + esc(a.timestamp) + ' &middot; ' + esc(a.hostname) + '</div>' +
            '<div class="alert-msg">' + esc(a.message) + '</div></div>';
        }).join('');
      })
      .catch(function() {});
  }

  function initSSE() {
    var evtSource;
    function connect() {
      if (evtSource) evtSource.close();
      evtSource = new EventSource('/api/metrics/stream');
      evtSource.onmessage = function(event) {
        try {
          var data = JSON.parse(event.data);
          if (data && data.hostname) updateDashboard(data);
        } catch(e) {}
      };
      evtSource.onerror = function() {
        evtSource.close();
        setTimeout(connect, 3000);
      };
    }
    connect();
  }

  function init() {
    fetchLatest();
    fetchAlerts();
    initSSE();
    setInterval(fetchLatest, 10000);
    setInterval(fetchAlerts, 15000);
  }

  document.addEventListener('DOMContentLoaded', init);
})();
