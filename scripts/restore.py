"""停止服务后，从指定快照恢复数据。"""
import json
import os
import re
import shutil
import sys
import tempfile
from pathlib import Path

from backup import BACKUPS, DATA, DB, check, digest, lock, snapshots, timestamp, uploads


def activate(data, stage):
    live = data / "live"
    previous = data / ("previous-" + timestamp())
    if live.exists():
        live.rename(previous)
    try:
        stage.rename(live)
    except BaseException:
        if previous.exists():
            previous.rename(live)
        raise
    if previous.exists():
        print("原数据保存在", previous)
    print("恢复成功")
    return previous


def rollback(data, name):
    with lock(data / ".app.lock"), lock(data / ".backup.lock"):
        previous = data / name
        if not re.fullmatch(r"previous-[0-9]{8}T[0-9]{12}Z", name) or previous.is_symlink():
            raise ValueError("无效的回滚目录名")
        check(previous / DB)
        uploads(previous)
        return activate(data, previous)


def restore(data, folder, name):
    with lock(data / ".app.lock"), lock(data / ".backup.lock"):
        source = folder / name
        if source not in snapshots(folder) or name != source.name:
            raise ValueError("未找到指定快照")
        manifest = source / "manifest.json"
        if manifest.is_symlink() or (source / DB).is_symlink():
            raise ValueError("不支持符号链接")
        expected = json.loads(manifest.read_text(encoding="utf8"))
        with tempfile.TemporaryDirectory(dir=data) as tmp:
            stage = Path(tmp)
            shutil.copytree(source / "uploads", stage / "uploads", symlinks=True)
            shutil.copyfile(source / DB, stage / DB)
            actual = uploads(stage)
            actual[DB] = digest(stage / DB)
            if actual != expected:
                raise ValueError("快照校验失败，原数据保持不变")
            check(stage / DB)
            return activate(data, stage)


if __name__ == "__main__":
    os.umask(0o077)
    if len(sys.argv) == 3 and sys.argv[1] == "--confirm":
        restore(DATA, BACKUPS, sys.argv[2])
    elif len(sys.argv) == 3 and sys.argv[1] == "--rollback":
        rollback(DATA, sys.argv[2])
    else:
        sys.exit("用法：restore.py --confirm 快照名 或 --rollback 原目录名")
