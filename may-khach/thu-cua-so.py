#!/usr/bin/env python3
"""Mở chat-thu trong cửa sổ lệnh ảo (pty) của Mac/Linux, gõ tiếng Việt kiểu Unikey rồi thoát.
Dùng: python3 thu-cua-so.py <đường dẫn chat-thu>"""
import fcntl, os, pty, select, struct, sys, termios, time

pid, fd = pty.fork()
if pid == 0:
    os.environ['TERM'] = 'xterm-256color'
    time.sleep(0.3)
    os.execv(sys.argv[1], [sys.argv[1]])
fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack('HHHH', 24, 100, 0, 0))
tat_ca = b''

def cho(chu, giay=30):
    global tat_ca
    het = time.time() + giay
    while chu.encode() not in tat_ca:
        if time.time() > het:
            sys.exit('KHÔNG THẤY: %s\n%r' % (chu, tat_ca[-800:]))
        if select.select([fd], [], [], 0.2)[0]:
            try:
                tat_ca += os.read(fd, 65536)
            except OSError:
                sys.exit('App dừng sớm:\n%r' % tat_ca[-800:])

def go(s):
    os.write(fd, s.encode())
    time.sleep(0.05)

cho('Chào')
for s in ['tie', '\x7fê', '\x7fế', 'ng Vie', '\x7fệ', 't', '\r']:
    go(s)
cho('Tôi nhận được 10 ký tự: "tiếng Việt"')
go('/thoat\r')
cho('\x1b[?1049l')
_, kq = os.waitpid(pid, 0)
sys.exit('Mã thoát %d' % kq if kq else print('ĐẠT: mở cửa sổ, gõ tiếng Việt, gửi, nhận, thoát'))
