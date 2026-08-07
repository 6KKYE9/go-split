按行数把一个大文件拆成几块，输出 part_001.txt 这样的一堆文件。

用法：
  go-split -l 1000 大文件.txt
  go-split -b 1048576 大文件.bin          # 按字节数切块（每块 1MB）
  go-split -l 100 -suffix part 大文件.txt  # 自定义输出扩展名
  go-split -l 100 -keep 大文件.txt          # 用原文件名做前缀：大文件_001.txt
  go-split -l 100 -o 输出目录 大文件.txt     # 拆到指定目录里

参数：
  -l 行数    每块多少行（默认 100，和 -b 二选一）
  -b 字节    改成按字节数切块，比如 -b 1048576 表示每块 1MB
  -o 前缀    输出文件前缀（默认 part）；给一个已存在的目录就拆到该目录
  -suffix 名 自定义输出文件扩展名（默认按输入文件或 txt/bin）
  -keep      用首个输入文件名（不含扩展名）做前缀，而不是默认的 part

测试：
  go test
