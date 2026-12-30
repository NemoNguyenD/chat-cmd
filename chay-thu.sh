#!/usr/bin/env bash
# Chạy một lệnh kiểm thử trên GitHub; hỏng thì đưa phần lỗi ra mục Annotations để đọc được ngay.
"$@" 2>&1 | tee /tmp/ket-qua.txt
ma=${PIPESTATUS[0]}
if [ "$ma" -ne 0 ]; then
  loi=$(grep -aE -A6 -e '--- FAIL|panic:|^FAIL|not ok|✖|KHÔNG THẤY|App dừng|error:|Error' /tmp/ket-qua.txt | head -60 | cut -c1-300)
  loi=${loi//'%'/'%25'}; loi=${loi//$'\r'/}; loi=${loi//$'\n'/'%0A'}
  echo "::error title=Bài thử hỏng::$loi"
fi
exit "$ma"
