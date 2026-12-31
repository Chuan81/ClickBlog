"""仅在临时目录内演练备份与恢复。"""
import sqlite3
import tempfile
import unittest
from contextlib import closing
from pathlib import Path
from unittest.mock import patch

from backup import DB, backup, lock, schedule, snapshots, uploads
from restore import restore, rollback


class SnapshotTest(unittest.TestCase):
    def test_retry(self):
        with tempfile.TemporaryDirectory(dir=".") as tmp:
            folder = Path(tmp)
            with patch("backup.traceback.print_exc") as report, \
                    patch("backup.time.sleep", side_effect=SystemExit) as sleep:
                with self.assertRaises(SystemExit):
                    schedule(folder, folder, 7, 24)
                report.assert_called_once()
                sleep.assert_called_once_with(60)
            self.assertFalse(snapshots(folder))

    def test_roundtrip(self):
        with tempfile.TemporaryDirectory(dir=".") as tmp:
            data = Path(tmp)
            folder = data / "backups"
            folder.mkdir()
            live = data / "live"
            image = live / "uploads/示例/a.png"
            image.parent.mkdir(parents=True)
            image.write_bytes(b"first")
            with closing(sqlite3.connect(live / DB)) as db:
                db.execute("PRAGMA journal_mode=WAL")
                db.execute("CREATE TABLE articles(title TEXT)")
                db.execute("INSERT INTO articles VALUES ('文章')")
                db.commit()
                with patch("backup.time.sleep", side_effect=SystemExit) as sleep:
                    for _ in range(2):
                        with self.assertRaises(SystemExit):
                            schedule(data, folder, 7, 24)
                        self.assertGreater(sleep.call_args.args[0], 23 * 3600)
                    self.assertEqual(len(snapshots(folder)), 1)
                saved = backup(data, folder, 1)
                self.assertEqual(snapshots(folder), [saved])
                db.execute("DELETE FROM articles")
                db.commit()
            image.write_bytes(b"second")
            (live / (DB + "-wal")).write_bytes(b"stale")
            with lock(data / ".app.lock"), self.assertRaises(OSError):
                restore(data, folder, saved.name)
            previous = restore(data, folder, saved.name)
            self.assertEqual((previous / "uploads/示例/a.png").read_bytes(), b"second")
            self.assertFalse((live / (DB + "-wal")).exists())
            self.assertEqual(image.read_bytes(), b"first")
            with closing(sqlite3.connect(live / DB)) as db:
                self.assertEqual(db.execute("SELECT title FROM articles").fetchone(), ("文章",))
            (saved / "uploads/示例/a.png").write_bytes(b"damaged")
            with self.assertRaises(ValueError):
                restore(data, folder, saved.name)
            self.assertEqual(image.read_bytes(), b"first")
            with patch("backup.uploads", side_effect=[uploads(live), {}]):
                with self.assertRaises(RuntimeError):
                    backup(data, folder, 1)
            self.assertEqual(snapshots(folder), [saved])
            rollback(data, previous.name)
            self.assertEqual(image.read_bytes(), b"second")
            with closing(sqlite3.connect(live / DB)) as db:
                self.assertEqual(db.execute("SELECT * FROM articles").fetchall(), [])


if __name__ == "__main__":
    unittest.main()
