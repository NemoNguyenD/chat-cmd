// Chạy: npm test   (mở `wrangler dev` trên máy mình, không đưa gì lên mạng)
import { test, before, after } from 'node:test';
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { mkdtempSync, rmSync } from 'node:fs';
import { createServer } from 'node:net';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import WebSocket from 'ws';

const GT = 'chat-cmd.v1';
const THU_MUC = fileURLToPath(new URL('..', import.meta.url));
let may1, goc, gocNhanh;
const dangMo = [];
const phongMoi = () => randomBytes(32).toString('hex');
const cho = (ms) => new Promise((r) => setTimeout(r, ms));

const congTrong = () => new Promise((ok) => { const s = createServer().listen(0, '127.0.0.1', () => { const { port } = s.address(); s.close(() => ok(port)); }); });

// Mở `wrangler dev` thật, đọc đúng wrangler.toml sẽ dùng khi đưa lên mạng
async function moMay(...them) {
  const cong = await congTrong();
  // Mỗi máy một thư mục dữ liệu riêng: dùng chung thì lúc mở có thể khóa nhau (SQLITE_BUSY)
  const luu = mkdtempSync(join(tmpdir(), 'chat-cmd-'));
  const p = spawn(process.execPath, ['node_modules/wrangler/bin/wrangler.js', 'dev', '--ip', '127.0.0.1', '--port', String(cong), '--inspector-port', '0', '--persist-to', luu, ...them],
    { cwd: THU_MUC, env: { ...process.env, WRANGLER_SEND_METRICS: 'false', CI: '1' }, stdio: ['ignore', 'pipe', 'pipe'] });
  dangMo.push([p, luu]);
  p.nhatKy = ''; for (const s of [p.stdout, p.stderr]) s.on('data', (d) => { p.nhatKy += d; });
  for (let i = 0; i < 240 && p.exitCode === null; i++) {
    try { if ((await fetch(`http://127.0.0.1:${cong}/`)).ok) return [p, `ws://127.0.0.1:${cong}/`]; } catch { /* chưa mở xong */ }
    await cho(250);
  }
  throw new Error('Không mở được máy giả lập:\n' + p.nhatKy);
}

before(async () => {
  [[may1, goc], [, gocNhanh]] = await Promise.all([moMay('--var', 'THU_NGHIEM:1'), moMay('--var', 'HET_HAN_MS:1500')]);
});
const tat = (p) => (process.platform === 'win32' ? spawn('taskkill', ['/pid', String(p.pid), '/t', '/f']) : p.kill());
// Tắt cả những máy mở hỏng, nếu không Node sẽ chờ chúng mãi
after(async () => {
  for (const [p] of dangMo) tat(p);
  await cho(1000);
  for (const [, luu] of dangMo) try { rmSync(luu, { recursive: true, force: true }); } catch { /* đang bị giữ, để hệ điều hành dọn */ }
});

class Khach {
  constructor(phong, { headers = {}, may = goc, gt = GT } = {}) {
    this.hop = []; this.doi = []; this.chu = [];
    this.ws = new WebSocket(`${may}v1/${phong}`, gt, { headers, perMessageDeflate: false });
    this.ws.on('message', (d, nhiPhan) => {
      if (!nhiPhan) { this.chu.push(String(d)); return; }
      const w = this.doi.shift(); w ? w(d) : this.hop.push(d);
    });
    this.dong = new Promise((r) => this.ws.on('close', (ma) => r(ma)));
    this.vao = new Promise((ok, loi) => {
      this.ws.on('open', ok); this.ws.on('error', loi);
      this.ws.on('unexpected-response', (_q, t) => { const e = new Error('HTTP ' + t.statusCode); e.ma = t.statusCode; loi(e); t.resume(); });
    });
    this.vao.catch(() => {});
  }
  nhan(ms = 3000) {
    if (this.hop.length) return Promise.resolve(this.hop.shift());
    return new Promise((ok, loi) => {
      const h = setTimeout(() => { this.doi = this.doi.filter((x) => x !== w); loi(new Error('hết giờ chờ tin')); }, ms);
      const w = (d) => { clearTimeout(h); ok(d); };
      this.doi.push(w);
    });
  }
  async nhanLoai(loai) { const k = await this.nhan(); assert.equal(k[0], loai, `cần ${loai.toString(16)}, nhận ${k.toString('hex')}`); return k; }
  async chao() {
    await this.vao;
    const k = await this.nhanLoai(0x10);
    this.id = k.subarray(1, 9); this.noiLai = k.subarray(9, 25).toString('hex');
    this.co = []; for (let i = 0; i < k[25]; i++) this.co.push(k.subarray(26 + i * 8, 34 + i * 8).toString('hex'));
    assert.equal(k.length, 26 + k[25] * 8);
    return this;
  }
  chung(so, d) { const b = Buffer.alloc(5); b[0] = 1; b.writeUInt32BE(so, 1); this.ws.send(Buffer.concat([b, Buffer.from(d)])); }
  rieng(id, d) { this.ws.send(Buffer.concat([Buffer.from([2]), id, Buffer.from(d)])); }
}
const vao = (p, o) => new Khach(p, o).chao();
const hex = (b) => Buffer.from(b).toString('hex');
async function maTuChoi(p, o) { try { await new Khach(p, o).vao; return 101; } catch (e) { return e.ma; } }

test('vào phòng, thấy nhau, gửi chung, báo đã nhận', async () => {
  const p = phongMoi();
  const a = await vao(p); assert.deepEqual(a.co, []);
  const b = await vao(p); assert.deepEqual(b.co, [hex(a.id)]);
  assert.equal(hex((await a.nhanLoai(0x11)).subarray(1)), hex(b.id));
  const c = await vao(p); assert.deepEqual(new Set(c.co), new Set([hex(a.id), hex(b.id)]));
  await a.nhanLoai(0x11); await b.nhanLoai(0x11);
  a.chung(7, 'du-lieu');
  for (const x of [b, c]) { const k = await x.nhanLoai(0x20); assert.equal(hex(k.subarray(1, 9)), hex(a.id)); assert.equal(String(k.subarray(9)), 'du-lieu'); }
  const n = await a.nhanLoai(0x13); assert.equal(n.readUInt32BE(1), 7); assert.equal(n[5], 2);
  await cho(100); assert.equal(a.hop.length, 0, 'người gửi không nhận lại tin của mình');
  a.ws.close(); await b.nhanLoai(0x12); await cho(150); assert.equal(b.hop.length, 0, 'chỉ báo ra 1 lần');
  b.ws.close(); c.ws.close();
});

test('gửi riêng chỉ tới đúng người; người nhận không có thì báo lỗi 4', async () => {
  const p = phongMoi(); const a = await vao(p), b = await vao(p), c = await vao(p);
  await a.nhan(); await a.nhan(); await b.nhan();
  a.rieng(c.id, 'khoa'); const k = await c.nhanLoai(0x21);
  assert.equal(hex(k.subarray(1, 9)), hex(a.id)); assert.equal(String(k.subarray(9)), 'khoa');
  await cho(100); assert.equal(b.hop.length, 0);
  a.rieng(randomBytes(8), 'x'); assert.equal((await a.nhanLoai(0x1f))[1], 4);
  a.ws.send(Buffer.from([3, 1, 2, 3, 4, 5, 6, 7, 8])); assert.equal(hex(await a.nhan()), '140102030405060708');
  for (const x of [a, b, c]) x.ws.close();
});

test('hai phòng khác nhau không lẫn tin', async () => {
  const a = await vao(phongMoi()), b = await vao(phongMoi());
  a.chung(1, 'bi-mat'); assert.equal((await a.nhanLoai(0x13))[5], 0);
  await cho(150); assert.equal(b.hop.length, 0); a.ws.close(); b.ws.close();
});

test('đủ 10 người thì người 11 bị từ chối (409), có người ra thì vào được', async () => {
  const p = phongMoi(); const ds = [];
  for (let i = 0; i < 10; i++) ds.push(await vao(p));
  assert.equal(await maTuChoi(p), 409);
  ds[3].ws.close(); await ds[3].dong; await cho(100);
  const moi = await vao(p); assert.equal(moi.co.length, 9);
  for (const x of [...ds, moi]) x.ws.close();
});

test('15 người vào cùng lúc: đúng 10 vào được', async () => {
  const p = phongMoi(); const ds = Array.from({ length: 15 }, () => new Khach(p));
  const kq = await Promise.allSettled(ds.map((x) => x.vao));
  assert.equal(kq.filter((x) => x.status === 'fulfilled').length, 10);
  assert.ok(kq.filter((x) => x.status === 'rejected').every((x) => x.reason.ma === 409));
  for (const x of ds) x.ws.terminate();
});

test('từ chối: trình duyệt, sai đường dẫn, sai giao thức, không phải WebSocket', async () => {
  assert.equal(await maTuChoi(phongMoi(), { headers: { Origin: 'https://la.example' } }), 403);
  assert.equal(await maTuChoi('abc'), 404);
  assert.equal(await maTuChoi(phongMoi(), { gt: 'chat-cmd.v0' }), 426);
  assert.equal((await fetch(goc.replace('ws', 'http') + 'v1/' + phongMoi())).status, 426);
  assert.equal((await fetch(goc.replace('ws', 'http'))).status, 200);
});

test('khung sai, quá dài, gửi quá nhanh đều bị ngắt với mã riêng', async () => {
  const thu = async (gui, loi, ma) => { const a = await vao(phongMoi()); gui(a); let k; do k = await a.nhan(); while (k[0] !== 0x1f); assert.equal(k[1], loi); assert.equal(await a.dong, ma); };
  await thu((a) => a.ws.send(Buffer.from([0x99, 1])), 1, 4001);
  await thu((a) => a.ws.send(Buffer.alloc(0)), 1, 4001);
  await thu((a) => a.ws.send('chu'), 1, 4001);
  await thu((a) => a.chung(1, Buffer.alloc(4092)), 2, 4002);
  await thu((a) => { for (let i = 0; i < 60; i++) a.chung(i, 'x'); }, 3, 4003);
  const a = await vao(phongMoi()); a.chung(1, Buffer.alloc(4091)); await a.nhanLoai(0x13); a.ws.close(); // vừa đủ 4096
});

test('vào lại sau khi rớt mạng thay đúng kết nối cũ, kể cả khi phòng đầy; mã sai thì không', async () => {
  const p = phongMoi(); const ds = [];
  for (let i = 0; i < 10; i++) ds.push(await vao(p));
  assert.equal(await maTuChoi(p, { headers: { 'X-Chat-Thay': '00'.repeat(16) } }), 409);
  const lai = await vao(p, { headers: { 'X-Chat-Thay': ds[0].noiLai } });
  assert.equal(await ds[0].dong, 4004); assert.equal(lai.co.length, 9); assert.ok(!lai.co.includes(hex(ds[0].id)));
  for (const x of [...ds, lai]) x.ws.terminate();
});

test('máy mất mạng (không gửi "p") bị dọn; máy còn gửi "p" được giữ', async () => {
  const p = phongMoi(); const o = { may: gocNhanh };
  const treo = await vao(p, o), song = await vao(p, o); await treo.nhan();
  const nhip = setInterval(() => song.ws.send('p'), 300);
  await cho(2200);
  assert.ok(song.chu.length >= 5 && song.chu.every((x) => x === 'o'));
  const moi = await vao(p, o);
  assert.deepEqual(moi.co, [hex(song.id)]); assert.equal(hex((await song.nhanLoai(0x12)).subarray(1)), hex(treo.id));
  clearInterval(nhip); for (const x of [treo, song, moi]) x.ws.terminate();
});

test('phòng ngủ rồi thức dậy: kết nối và danh sách người vẫn còn', { timeout: 40000 }, async () => {
  const p = phongMoi(); const a = await vao(p), b = await vao(p); await a.nhan();
  const soLan = () => (may1.nhatKy.match(/KHOI-TAO-PHONG/g) || []).length;
  await cho(300); const truoc = soLan();
  await cho(14000);
  a.chung(9, 'sau-khi-ngu'); assert.equal(String((await b.nhanLoai(0x20)).subarray(9)), 'sau-khi-ngu');
  assert.equal((await a.nhanLoai(0x13))[5], 1);
  await cho(300); assert.equal(soLan(), truoc + 1, 'phòng phải ngủ thật rồi được dựng lại');
  const c = await vao(p); assert.equal(c.co.length, 2); for (const x of [a, b, c]) x.ws.close();
});

test('nhiều tin liên tiếp tới đủ, đúng thứ tự', async () => {
  const p = phongMoi(); const a = await vao(p), b = await vao(p); await a.nhan();
  for (let i = 0; i < 35; i++) a.chung(i, String(i));
  for (let i = 0; i < 35; i++) assert.equal(String((await b.nhanLoai(0x20)).subarray(9)), String(i));
  a.ws.close(); b.ws.close();
});
