// Server chuyển tin của lệnh `chat`. Chỉ chuyển dữ liệu ĐÃ MÃ HÓA giữa các máy trong phòng:
// không giải mã, không ghi xuống đĩa, không ghi nhật ký.
//
// Kết nối:  wss://<server>/v1/<số hiệu phòng: 64 ký tự hex>
//   Header bắt buộc:  Sec-WebSocket-Protocol: chat-cmd.v1
//   Header tùy chọn:  X-Chat-Thay: <mã nối lại>   (vào lại sau khi rớt mạng, thay kết nối cũ còn treo)
//   Bị từ chối:       403 từ trình duyệt · 404 sai đường dẫn · 409 phòng đầy · 426 sai giao thức
//
// Khung nhị phân, byte đầu là loại; id = 8 byte do server cấp cho mỗi kết nối.
//   Máy khách gửi:
//     01 GUI_CHUNG   số thứ tự(4) + dữ liệu        gửi cả phòng, server trả DA_NHAN
//     02 GUI_RIENG   id người nhận(8) + dữ liệu     dùng để trao đổi khóa
//     03 DO_TRE      8 byte bất kỳ                  server trả lại nguyên 8 byte
//   Server gửi:
//     10 CHAO        id của mình(8) + mã nối lại(16) + số người(1) + id từng người đang có(8 mỗi người)
//     11 VAO         id(8)
//     12 RA          id(8)
//     13 DA_NHAN     số thứ tự(4) + số máy đã chuyển tới(1)
//     14 DO_TRE_TRA  8 byte đã nhận
//     1F LOI         mã lỗi(1)
//     20 TIN_CHUNG   id người gửi(8) + dữ liệu
//     21 TIN_RIENG   id người gửi(8) + dữ liệu
// Giữ kết nối: máy khách gửi chữ "p" mỗi 30 giây, server tự trả "o" (không đánh thức phòng).

import { DurableObject } from 'cloudflare:workers';

const GIAO_THUC = 'chat-cmd.v1';
const TOI_DA_NGUOI = 10;
const TOI_DA_KHUNG = 4096;      // byte, tính cả byte loại
const TIN_MOI_GIAY = 10;
const TIN_DON = 40;             // cho phép gửi dồn khi mới vào phòng (trao đổi khóa)
const MAC_DINH_HET_HAN = 95000; // ms không thấy "p" thì coi là đã mất kết nối (lỡ 3 lần)

const L = { GUI_CHUNG: 0x01, GUI_RIENG: 0x02, DO_TRE: 0x03, CHAO: 0x10, VAO: 0x11, RA: 0x12, DA_NHAN: 0x13,
  DO_TRE_TRA: 0x14, LOI: 0x1f, TIN_CHUNG: 0x20, TIN_RIENG: 0x21 };
const LOI = { KHUNG_SAI: 1, QUA_DAI: 2, QUA_NHANH: 3, KHONG_CO_NGUOI_NHAN: 4 };
const DONG = { KHUNG_SAI: 4001, QUA_DAI: 4002, QUA_NHANH: 4003, BI_THAY: 4004, HET_HAN: 4005 };

const hex = (b) => Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('');
const tuHex = (s) => Uint8Array.from(s.match(/../g), (x) => parseInt(x, 16));
const ngauNhien = (n) => crypto.getRandomValues(new Uint8Array(n));
function ghep(...phan) {
  const ra = new Uint8Array(phan.reduce((t, p) => t + p.length, 0));
  let i = 0;
  for (const p of phan) { ra.set(p, i); i += p.length; }
  return ra;
}
const tuChoi = (ma, chu) => new Response(chu + '\n', { status: ma, headers: { 'content-type': 'text/plain; charset=utf-8' } });

export default {
  async fetch(yeuCau, env) {
    const duong = new URL(yeuCau.url).pathname;
    if (duong === '/') return new Response('chat-cmd\n');
    const khop = /^\/v1\/([0-9a-f]{64})$/.exec(duong);
    if (!khop) return tuChoi(404, 'Khong tim thay');
    // Trình duyệt luôn gửi Origin; app thì không. Chặn để trang web lạ không mượn được server.
    if (yeuCau.headers.has('Origin')) return tuChoi(403, 'Khong ho tro trinh duyet');
    if ((yeuCau.headers.get('Upgrade') || '').toLowerCase() !== 'websocket'
      || yeuCau.headers.get('Sec-WebSocket-Protocol') !== GIAO_THUC) return tuChoi(426, 'Sai giao thuc hoac app qua cu');
    const phong = env.PHONG.get(env.PHONG.idFromName(khop[1]), { locationHint: 'apac-se' });
    return phong.fetch(yeuCau);
  },
};

export class Phong extends DurableObject {
  constructor(ctx, env) {
    super(ctx, env);
    this.hetHan = Number(env.HET_HAN_MS) || MAC_DINH_HET_HAN;
    this.gao = new WeakMap();   // hạn mức gửi; mất khi phòng ngủ cũng không sao
    this.donLanCuoi = 0;
    if (env.THU_NGHIEM) console.log('KHOI-TAO-PHONG ' + ctx.id); // chỉ dùng khi kiểm thử
    ctx.setWebSocketAutoResponse(new WebSocketRequestResponsePair('p', 'o'));
  }

  // Các kết nối còn sống, trừ `tru`
  nguoi(tru) {
    return this.ctx.getWebSockets().filter((ws) => ws !== tru && ws.readyState === WebSocket.OPEN && !ws.deserializeAttachment()?.roi);
  }

  gui(ws, khung) {
    try { ws.send(khung); return true; } catch { return false; }
  }

  phat(khung, tru) {
    let n = 0;
    for (const ws of this.nguoi(tru)) if (this.gui(ws, khung)) n++;
    return n;
  }

  // Đưa 1 kết nối ra khỏi phòng, chỉ báo cho người khác 1 lần. Từ lúc này nó không gửi/nhận được tin nữa,
  // dù phía kia có thể thấy kết nối đóng chậm (máy giả lập: khoảng 10 giây).
  choRa(ws, ma, lyDo) {
    const tt = ws.deserializeAttachment();
    if (!tt || tt.roi) return;
    ws.serializeAttachment({ ...tt, roi: true });
    try { ws.close(ma, lyDo); } catch { /* đã đóng */ }
    this.phat(ghep([L.RA], tuHex(tt.id)), ws);
  }

  // Dọn máy đã mất mạng mà chưa kịp báo đóng
  don() {
    const gio = Date.now();
    this.donLanCuoi = gio;
    for (const ws of this.nguoi()) {
      const lanCuoi = this.ctx.getWebSocketAutoResponseTimestamp(ws)?.getTime() ?? 0;
      if (gio - Math.max(lanCuoi, ws.deserializeAttachment().vao) > this.hetHan) this.choRa(ws, DONG.HET_HAN, 'het han');
    }
  }

  async fetch(yeuCau) {
    this.don();
    const thay = yeuCau.headers.get('X-Chat-Thay');
    if (thay) {
      const cu = this.nguoi().find((ws) => ws.deserializeAttachment().noiLai === thay);
      if (cu) this.choRa(cu, DONG.BI_THAY, 'vao lai');
    }
    const dangCo = this.nguoi();
    if (dangCo.length >= TOI_DA_NGUOI) return tuChoi(409, 'Phong da du ' + TOI_DA_NGUOI + ' nguoi');

    const { 0: phiaKhach, 1: ws } = new WebSocketPair();
    const id = ngauNhien(8);
    const noiLai = ngauNhien(16);
    this.ctx.acceptWebSocket(ws);
    ws.serializeAttachment({ id: hex(id), noiLai: hex(noiLai), vao: Date.now() });
    this.gui(ws, ghep([L.CHAO], id, noiLai, [dangCo.length], ...dangCo.map((x) => tuHex(x.deserializeAttachment().id))));
    this.phat(ghep([L.VAO], id), ws);
    return new Response(null, { status: 101, webSocket: phiaKhach, headers: { 'Sec-WebSocket-Protocol': GIAO_THUC } });
  }

  conHanMuc(ws) {
    const gio = Date.now();
    const g = this.gao.get(ws) ?? { con: TIN_DON, luc: gio };
    g.con = Math.min(TIN_DON, g.con + ((gio - g.luc) / 1000) * TIN_MOI_GIAY);
    g.luc = gio;
    this.gao.set(ws, g);
    if (g.con < 1) return false;
    g.con -= 1;
    return true;
  }

  loi(ws, ma, maDong) {
    this.gui(ws, ghep([L.LOI], [ma]));
    if (maDong) this.choRa(ws, maDong, 'loi ' + ma);
  }

  async webSocketMessage(ws, tin) {
    const tt = ws.deserializeAttachment();
    if (!tt || tt.roi) return;
    if (!this.conHanMuc(ws)) return this.loi(ws, LOI.QUA_NHANH, DONG.QUA_NHANH);
    if (typeof tin === 'string') return this.loi(ws, LOI.KHUNG_SAI, DONG.KHUNG_SAI);
    const k = new Uint8Array(tin);
    if (k.length > TOI_DA_KHUNG) return this.loi(ws, LOI.QUA_DAI, DONG.QUA_DAI);

    if (k[0] === L.GUI_CHUNG && k.length > 5) {
      const n = this.phat(ghep([L.TIN_CHUNG], tuHex(tt.id), k.subarray(5)), ws);
      this.gui(ws, ghep([L.DA_NHAN], k.subarray(1, 5), [n]));
    } else if (k[0] === L.GUI_RIENG && k.length > 9) {
      const toi = hex(k.subarray(1, 9));
      const dich = this.nguoi(ws).find((x) => x.deserializeAttachment().id === toi);
      if (!dich || !this.gui(dich, ghep([L.TIN_RIENG], tuHex(tt.id), k.subarray(9)))) this.loi(ws, LOI.KHONG_CO_NGUOI_NHAN);
    } else if (k[0] === L.DO_TRE && k.length === 9) {
      this.gui(ws, ghep([L.DO_TRE_TRA], k.subarray(1)));
    } else {
      return this.loi(ws, LOI.KHUNG_SAI, DONG.KHUNG_SAI);
    }
    if (Date.now() - this.donLanCuoi > this.hetHan / 3) this.don();
  }

  async webSocketClose(ws) { this.choRa(ws, 1000, 'tam biet'); }

  async webSocketError(ws) { this.choRa(ws, 1011, 'loi ket noi'); }
}
