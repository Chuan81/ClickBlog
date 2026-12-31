"""ClickBlog 容器入口与 SQLite 在线备份。"""
import hashlib
import json
import os
import re
import shutil
import sqlite3
import sys
import tempfile
import time
import traceback
from contextlib import closing, contextmanager
from datetime import datetime, timezone
from pathlib import Path

DATA = Path("/data")
BACKUPS = Path("/backups")
DB = "clickblog.db"
NAME = re.compile(r"clickblog-[0-9]{8}T[0-9]{12}Z")


@contextmanager
def lock(path):
    with path.open("a+b") as handle:
        if os.name == "nt":
            import msvcrt
            msvcrt.locking(handle.fileno(), msvcrt.LK_NBLCK, 1)
        else:
            import fcntl
            fcntl.flock(handle, fcntl.LOCK_EX | fcntl.LOCK_NB)
        yield handle


def timestamp():
    return datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%S%fZ")


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def uploads(root):
    folder = root / "uploads"
    if folder.is_symlink() or not folder.is_dir():
        raise ValueError("缺少上传目录或目录为符号链接")
    hashes = {}

    def scan(directory):
        for entry in directory.iterdir():
            if entry.is_symlink():
                raise ValueError("不支持符号链接")
            if entry.is_dir():
                scan(entry)
            elif entry.is_file():
                hashes[entry.relative_to(root).as_posix()] = digest(entry)
            else:
                raise ValueError("不支持特殊文件")

    scan(folder)
    return hashes


def readonly(path):
    return sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True)


def check(path):
    if path.is_symlink() or not path.is_file() or not path.stat().st_size:
        raise ValueError("数据库文件无效")
    with closing(readonly(path)) as db:
        if db.execute("PRAGMA integrity_check").fetchall() != [("ok",)]:
            raise ValueError("数据库完整性检查失败")


def snapshots(folder):
    return sorted(p for p in folder.iterdir()
                  if NAME.fullmatch(p.name) and not p.is_symlink()
                  and p.is_dir() and (p / "manifest.json").is_file())


def backup(data, folder, keep):
    if keep < 1:
        raise ValueError("BACKUP_KEEP 必须为正整数")
    live = data / "live"
    with lock(data / ".backup.lock"), tempfile.TemporaryDirectory(dir=folder) as tmp:
        stage = Path(tmp)
        before = uploads(live)
        shutil.copytree(live / "uploads", stage / "uploads", symlinks=True)
        with closing(readonly(live / DB)) as src, closing(sqlite3.connect(stage / DB)) as dst:
            src.backup(dst)
            dst.execute("PRAGMA journal_mode=DELETE")
        if before != uploads(live) or before != uploads(stage):
            raise RuntimeError("备份期间上传文件发生变化，请重试")
        check(stage / DB)
        before[DB] = digest(stage / DB)
        (stage / "manifest.json").write_text(json.dumps(before, sort_keys=True), encoding="utf8")
        result = folder / ("clickblog-" + timestamp())
        stage.rename(result)
        print("备份成功", result.name)
        for old in snapshots(folder)[:-keep]:
            if old != result:
                shutil.rmtree(old)
        return result


def schedule(data, folder, keep, hours):
    if min(hours, keep) < 1:
        sys.exit("备份间隔和保留份数必须为正整数")
    while True:
        try:
            existing = snapshots(folder)
            if existing:
                elapsed = time.time() - existing[-1].stat().st_mtime
                if 0 <= elapsed < hours * 3600:
                    time.sleep(hours * 3600 - elapsed)
                    continue
            backup(data, folder, keep)
        except Exception:
            traceback.print_exc()
            time.sleep(60)


def main():
    os.umask(0o077)
    if sys.argv[1:] == ["serve"]:
        with lock(DATA / ".app.lock") as handle:
            if not (DATA / "live/uploads").is_dir():
                sys.exit("数据目录缺失，请检查恢复状态")
            os.set_inheritable(handle.fileno(), True)
            os.execv("/app/clickblog", ["clickblog"])
    if sys.argv[1:] == ["list"]:
        for entry in snapshots(BACKUPS):
            print(entry.name)
        return
    keep = int(os.getenv("BACKUP_KEEP", "7"))
    if sys.argv[1:] == ["once"]:
        backup(DATA, BACKUPS, keep)
        return
    if sys.argv[1:] != ["schedule"]:
        sys.exit("用法：backup.py serve|once|schedule|list")
    hours = int(os.getenv("BACKUP_INTERVAL_HOURS", "24"))
    schedule(DATA, BACKUPS, keep, hours)


if __name__ == "__main__":
    main()
