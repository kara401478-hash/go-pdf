package server

import (
	"fmt"
	"log"
	"net/http"
)

type Server struct {
	port int
}

func New(port int) *Server {
	return &Server{port: port}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, ui)
	})

	addr := fmt.Sprintf(":%d", s.port)
	log.Printf("🚀 go-pdf 起動 → http://localhost%s", addr)
	return http.ListenAndServe(addr, mux)
}

const ui = `<!DOCTYPE html>
<html lang="ja">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>go-pdf</title>
<script src="https://cdnjs.cloudflare.com/ajax/libs/pdf-lib/1.17.1/pdf-lib.min.js"></script>
<script src="https://cdnjs.cloudflare.com/ajax/libs/pdf.js/3.11.174/pdf.min.js"></script>
<style>
* { box-sizing: border-box; margin: 0; padding: 0; }
body { font-family: system-ui, sans-serif; background: #f5f5f4; color: #1c1917; min-height: 100vh; }
.header { background: white; border-bottom: 1px solid #e7e5e4; padding: 1rem 1.5rem; display: flex; align-items: center; gap: 10px; }
.dot { width: 10px; height: 10px; border-radius: 50%; background: #4ade80; }
.title { font-size: 18px; font-weight: 600; }
.container { max-width: 800px; margin: 0 auto; padding: 1.5rem; }
.tabs { display: flex; gap: 8px; margin-bottom: 1.25rem; }
.tab { padding: 8px 20px; border-radius: 8px; border: 1px solid #d4d4d4; background: white; font-size: 14px; cursor: pointer; font-weight: 500; transition: all .15s; color: #78716c; }
.tab.active { background: #7c3aed; color: white; border-color: #7c3aed; }
.card { background: white; border: 1px solid #e7e5e4; border-radius: 12px; padding: 1.25rem; margin-bottom: 1rem; }
.card-title { font-size: 14px; font-weight: 600; color: #78716c; text-transform: uppercase; letter-spacing: 0.05em; margin-bottom: 1rem; }
.dropzone { border: 2px dashed #d4d4d4; border-radius: 10px; padding: 2.5rem; text-align: center; cursor: pointer; transition: all .2s; background: #fafaf9; }
.dropzone:hover, .dropzone.dragover { border-color: #7c3aed; background: #faf5ff; }
.dropzone-icon { font-size: 36px; margin-bottom: 8px; }
.dropzone-text { font-size: 14px; color: #78716c; }
.dropzone-sub { font-size: 12px; color: #a8a29e; margin-top: 4px; }
.file-list { margin-top: 1rem; }
.file-item { display: flex; align-items: center; gap: 10px; padding: 8px 12px; background: #f5f5f4; border-radius: 8px; margin-bottom: 6px; font-size: 13px; }
.file-item .name { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.file-item .size { color: #78716c; font-size: 12px; white-space: nowrap; }
.file-item .remove { color: #ef4444; cursor: pointer; font-size: 16px; padding: 2px 6px; border-radius: 4px; }
.file-item .remove:hover { background: #fee2e2; }
.btn { padding: 9px 18px; border-radius: 8px; border: none; font-size: 14px; cursor: pointer; font-weight: 500; transition: all .15s; }
.btn-primary { background: #7c3aed; color: white; width: 100%; margin-top: 1rem; font-size: 15px; padding: 12px; }
.btn-primary:hover { background: #6d28d9; }
.btn-primary:disabled { background: #c4b5fd; cursor: not-allowed; }
.field { margin-bottom: 12px; }
.field label { display: block; font-size: 13px; color: #78716c; margin-bottom: 4px; }
.field input { width: 100%; padding: 8px 12px; border: 1px solid #d4d4d4; border-radius: 8px; font-size: 14px; outline: none; }
.field input:focus { border-color: #a78bfa; }
.row { display: flex; gap: 10px; }
.row .field { flex: 1; }
.msg { padding: 10px 14px; border-radius: 8px; font-size: 13px; margin-top: 10px; display: none; }
.msg.success { background: #f0fdf4; color: #166534; border: 1px solid #bbf7d0; }
.msg.error { background: #fef2f2; color: #991b1b; border: 1px solid #fecaca; }
.msg.info { background: #eff6ff; color: #1e40af; border: 1px solid #bfdbfe; }
.panel { display: none; }
.panel.active { display: block; }
.progress { height: 6px; background: #e7e5e4; border-radius: 3px; margin-top: 10px; display: none; }
.progress-bar { height: 100%; background: #7c3aed; border-radius: 3px; transition: width .3s; }
</style>
</head>
<body>
<div class="header">
  <div class="dot"></div>
  <span class="title">go-pdf</span>
  <span style="margin-left:auto;font-size:13px;color:#78716c;">PDF 結合・分割ツール</span>
</div>
<div class="container">
  <div class="tabs">
    <button class="tab active" onclick="switchTab('merge')">📎 PDF結合</button>
    <button class="tab" onclick="switchTab('split')">✂️ PDF分割</button>
  </div>

  <!-- 結合パネル -->
  <div class="panel active" id="panel-merge">
    <div class="card">
      <div class="card-title">📎 複数のPDFを1つに結合</div>
      <div class="dropzone" id="merge-drop"
        onclick="document.getElementById('merge-input').click()"
        ondragover="onDragOver(event,'merge-drop')"
        ondragleave="onDragLeave('merge-drop')"
        ondrop="onDrop(event,'merge')">
        <div class="dropzone-icon">📄</div>
        <div class="dropzone-text">クリックまたはドラッグ&ドロップでPDFを追加</div>
        <div class="dropzone-sub">複数ファイルを選択できます</div>
      </div>
      <input type="file" id="merge-input" accept=".pdf" multiple style="display:none" onchange="addMergeFiles(this.files)">
      <div class="file-list" id="merge-list"></div>
      <div class="field" style="margin-top:1rem">
        <label>出力ファイル名</label>
        <input type="text" id="merge-name" value="結合.pdf" />
      </div>
      <button class="btn btn-primary" id="merge-btn" onclick="mergePDF()">結合してダウンロード</button>
      <div class="progress" id="merge-progress"><div class="progress-bar" id="merge-bar"></div></div>
      <div class="msg" id="merge-msg"></div>
    </div>
  </div>

  <!-- 分割パネル -->
  <div class="panel" id="panel-split">
    <div class="card">
      <div class="card-title">✂️ PDFを分割・ページ抽出</div>
      <div class="dropzone" id="split-drop"
        onclick="document.getElementById('split-input').click()"
        ondragover="onDragOver(event,'split-drop')"
        ondragleave="onDragLeave('split-drop')"
        ondrop="onDrop(event,'split')">
        <div class="dropzone-icon">📄</div>
        <div class="dropzone-text">クリックまたはドラッグ&ドロップでPDFを選択</div>
        <div class="dropzone-sub">1ファイルのみ</div>
      </div>
      <input type="file" id="split-input" accept=".pdf" style="display:none" onchange="setSplitFile(this.files[0])">
      <div id="split-info" style="display:none;margin-top:1rem;">
        <div class="file-item">
          <span>📄</span>
          <span class="name" id="split-filename"></span>
          <span class="size" id="split-pagecount"></span>
          <span class="remove" onclick="clearSplitFile()">×</span>
        </div>
        <div style="margin-top:1rem;">
          <div style="font-size:13px;font-weight:600;color:#78716c;margin-bottom:10px;">分割方法</div>
          <label style="display:flex;align-items:center;gap:8px;font-size:14px;margin-bottom:8px;cursor:pointer;">
            <input type="radio" name="split-mode" value="range" checked onchange="updateSplitMode()"> ページ範囲を指定して抽出
          </label>
          <label style="display:flex;align-items:center;gap:8px;font-size:14px;cursor:pointer;">
            <input type="radio" name="split-mode" value="each" onchange="updateSplitMode()"> 1ページずつ分割
          </label>
        </div>
        <div id="range-options" style="margin-top:1rem;">
          <div class="row">
            <div class="field">
              <label>開始ページ</label>
              <input type="number" id="split-from" min="1" value="1" />
            </div>
            <div class="field">
              <label>終了ページ</label>
              <input type="number" id="split-to" min="1" value="1" />
            </div>
          </div>
          <div class="field">
            <label>出力ファイル名</label>
            <input type="text" id="split-name" value="抽出.pdf" />
          </div>
        </div>
        <button class="btn btn-primary" id="split-btn" onclick="splitPDF()">分割してダウンロード</button>
        <div class="progress" id="split-progress"><div class="progress-bar" id="split-bar"></div></div>
        <div class="msg" id="split-msg"></div>
      </div>
    </div>
  </div>
</div>

<script>
// PDF.js worker設定
pdfjsLib.GlobalWorkerOptions.workerSrc = 'https://cdnjs.cloudflare.com/ajax/libs/pdf.js/3.11.174/pdf.worker.min.js';

const { PDFDocument, rgb } = PDFLib;

let mergeFiles = [];
let splitFile = null;
let splitPageCount = 0;

function switchTab(tab) {
  document.querySelectorAll('.tab').forEach((t, i) => {
    t.classList.toggle('active', (tab==='merge'&&i===0)||(tab==='split'&&i===1));
  });
  document.querySelectorAll('.panel').forEach((p, i) => {
    p.classList.toggle('active', (tab==='merge'&&i===0)||(tab==='split'&&i===1));
  });
}

function onDragOver(e, id) { e.preventDefault(); document.getElementById(id).classList.add('dragover'); }
function onDragLeave(id) { document.getElementById(id).classList.remove('dragover'); }
function onDrop(e, mode) {
  e.preventDefault();
  document.getElementById(mode+'-drop').classList.remove('dragover');
  const files = Array.from(e.dataTransfer.files).filter(f => f.type==='application/pdf');
  if (mode==='merge') addMergeFiles(files);
  else if (files.length>0) setSplitFile(files[0]);
}

function addMergeFiles(files) {
  Array.from(files).forEach(f => { if (!mergeFiles.find(x=>x.name===f.name)) mergeFiles.push(f); });
  renderMergeList();
}
function renderMergeList() {
  const list = document.getElementById('merge-list');
  if (!mergeFiles.length) { list.innerHTML=''; return; }
  list.innerHTML = mergeFiles.map((f,i) =>
    '<div class="file-item"><span>📄</span><span class="name">'+f.name+'</span><span class="size">'+formatBytes(f.size)+'</span><span class="remove" onclick="removeMergeFile('+i+')">×</span></div>'
  ).join('');
}
function removeMergeFile(i) { mergeFiles.splice(i,1); renderMergeList(); }

async function setSplitFile(file) {
  if (!file) return;
  splitFile = file;
  const buf = await file.arrayBuffer();
  const pdf = await pdfjsLib.getDocument({data: buf}).promise;
  splitPageCount = pdf.numPages;
  document.getElementById('split-filename').textContent = file.name;
  document.getElementById('split-pagecount').textContent = splitPageCount+'ページ';
  document.getElementById('split-to').value = splitPageCount;
  document.getElementById('split-to').max = splitPageCount;
  document.getElementById('split-from').max = splitPageCount;
  document.getElementById('split-info').style.display = 'block';
}
function clearSplitFile() {
  splitFile=null; splitPageCount=0;
  document.getElementById('split-info').style.display='none';
  document.getElementById('split-input').value='';
}
function updateSplitMode() {
  const mode = document.querySelector('input[name="split-mode"]:checked').value;
  document.getElementById('range-options').style.display = mode==='range'?'block':'none';
}

function showMsg(id, type, text) {
  const el = document.getElementById(id);
  el.className='msg '+type; el.textContent=text; el.style.display='block';
  if (type==='success') setTimeout(()=>el.style.display='none', 5000);
}
function setProgress(id, pct) {
  const prog = document.getElementById(id+'-progress');
  const bar = document.getElementById(id+'-bar');
  prog.style.display = pct>=100?'none':'block';
  bar.style.width = pct+'%';
}

// PDF.jsでページをCanvasに描画 → pdf-libで画像として結合
async function renderPageToImage(pdfJsDoc, pageNum, scale=2) {
  const page = await pdfJsDoc.getPage(pageNum);
  const viewport = page.getViewport({scale});
  const canvas = document.createElement('canvas');
  canvas.width = viewport.width;
  canvas.height = viewport.height;
  await page.render({canvasContext: canvas.getContext('2d'), viewport}).promise;
  return { dataUrl: canvas.toDataURL('image/jpeg', 0.95), width: viewport.width/scale, height: viewport.height/scale };
}

async function mergePDF() {
  if (mergeFiles.length < 2) { showMsg('merge-msg','error','2つ以上のPDFを追加してください'); return; }
  const btn = document.getElementById('merge-btn');
  btn.disabled = true;
  showMsg('merge-msg','info','⏳ 処理中...');
  setProgress('merge', 0);

  try {
    const outDoc = await PDFDocument.create();
    let processed = 0;
    const total = mergeFiles.reduce((a,_) => a, 0);

    for (const file of mergeFiles) {
      const buf = await file.arrayBuffer();
      const pdfJs = await pdfjsLib.getDocument({data: buf.slice(0)}).promise;
      const numPages = pdfJs.numPages;

      for (let i = 1; i <= numPages; i++) {
        const {dataUrl, width, height} = await renderPageToImage(pdfJs, i);
        const jpgData = dataUrl.split(',')[1];
        const jpgBytes = Uint8Array.from(atob(jpgData), c => c.charCodeAt(0));
        const jpgImage = await outDoc.embedJpg(jpgBytes);
        const page = outDoc.addPage([width, height]);
        page.drawImage(jpgImage, {x:0, y:0, width, height});
      }
      processed++;
      setProgress('merge', Math.round(processed/mergeFiles.length*90));
    }

    const bytes = await outDoc.save();
    download(bytes, document.getElementById('merge-name').value || '結合.pdf');
    setProgress('merge', 100);
    showMsg('merge-msg','success','✅ 結合完了！ダウンロードしました');
  } catch(e) {
    showMsg('merge-msg','error','エラー: '+e.message);
  }
  btn.disabled = false;
}

async function splitPDF() {
  if (!splitFile) { showMsg('split-msg','error','PDFを選択してください'); return; }
  const btn = document.getElementById('split-btn');
  btn.disabled = true;
  showMsg('split-msg','info','⏳ 処理中...');

  try {
    const buf = await splitFile.arrayBuffer();
    const pdfJs = await pdfjsLib.getDocument({data: buf}).promise;
    const mode = document.querySelector('input[name="split-mode"]:checked').value;

    const pageIndices = mode==='range'
      ? Array.from({length: parseInt(document.getElementById('split-to').value) - parseInt(document.getElementById('split-from').value)+1},
          (_,i) => parseInt(document.getElementById('split-from').value)+i)
      : Array.from({length: splitPageCount}, (_,i) => i+1);

    if (mode==='range') {
      const outDoc = await PDFDocument.create();
      for (const pageNum of pageIndices) {
        const {dataUrl, width, height} = await renderPageToImage(pdfJs, pageNum);
        const jpgData = dataUrl.split(',')[1];
        const jpgBytes = Uint8Array.from(atob(jpgData), c => c.charCodeAt(0));
        const jpgImage = await outDoc.embedJpg(jpgBytes);
        const page = outDoc.addPage([width, height]);
        page.drawImage(jpgImage, {x:0, y:0, width, height});
      }
      const bytes = await outDoc.save();
      download(bytes, document.getElementById('split-name').value || '抽出.pdf');
      showMsg('split-msg','success','✅ 抽出完了！');
    } else {
      for (let i = 0; i < pageIndices.length; i++) {
        const outDoc = await PDFDocument.create();
        const {dataUrl, width, height} = await renderPageToImage(pdfJs, pageIndices[i]);
        const jpgData = dataUrl.split(',')[1];
        const jpgBytes = Uint8Array.from(atob(jpgData), c => c.charCodeAt(0));
        const jpgImage = await outDoc.embedJpg(jpgBytes);
        const page = outDoc.addPage([width, height]);
        page.drawImage(jpgImage, {x:0, y:0, width, height});
        const bytes = await outDoc.save();
        download(bytes, 'page_'+(i+1)+'.pdf');
        setProgress('split', Math.round((i+1)/pageIndices.length*90));
        await new Promise(r=>setTimeout(r,150));
      }
      showMsg('split-msg','success','✅ 分割完了！'+pageIndices.length+'ファイルをダウンロードしました');
    }
  } catch(e) {
    showMsg('split-msg','error','エラー: '+e.message);
  }
  btn.disabled = false;
  setProgress('split', 100);
}

function download(bytes, filename) {
  const blob = new Blob([bytes], {type:'application/pdf'});
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href=url; a.download=filename; a.click();
  URL.revokeObjectURL(url);
}
function formatBytes(bytes) {
  if (bytes<1024) return bytes+' B';
  if (bytes<1024*1024) return (bytes/1024).toFixed(1)+' KB';
  return (bytes/1024/1024).toFixed(1)+' MB';
}
</script>
</body>
</html>`
