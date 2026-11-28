#!/usr/bin/env python3
"""zspace docker 全功能测试。
需要先运行：zspace docker setup --yes

测试覆盖：
1. docker ps    — 能列出容器
2. docker exec  — 有输出
3. docker cp    — 文件传输到容器 + 从容器拉出
4. docker logs  — 能拉日志（走 zdocker）
5. docker inspect — 能拿到容器元数据
"""

import os, subprocess, sys, tempfile, json
from pathlib import Path

DOCKER_HOST = os.environ.get("DOCKER_HOST", "tcp://192.168.0.72:12376")
env = {**os.environ, "DOCKER_HOST": DOCKER_HOST}

def run(cmd, **kw):
    return subprocess.run(cmd, capture_output=True, text=True, env=env, **kw)

def ok(label):
    print(f"  ✓  {label}")

def fail(label, detail=""):
    print(f"  ✗  {label}", file=sys.stderr)
    if detail:
        print(f"     {detail}", file=sys.stderr)
    return False

results = []

# ── 1. docker ps ──────────────────────────────────────────────────────────────
print("1. docker ps")
r = run(["docker", "ps", "--format", "{{.Names}}"])
if r.returncode != 0:
    results.append(fail("docker ps", r.stderr.strip()))
elif not r.stdout.strip():
    results.append(fail("docker ps 返回空"))
else:
    containers = r.stdout.strip().splitlines()
    ok(f"docker ps — {len(containers)} 个容器: {', '.join(containers[:5])}")
    results.append(True)

# ── 2. docker exec ────────────────────────────────────────────────────────────
print("2. docker exec")
r = run(["docker", "exec", "books", "sh", "-c", "echo HELLO_FROM_EXEC"])
if r.returncode != 0:
    results.append(fail("docker exec", r.stderr.strip()))
elif "HELLO_FROM_EXEC" not in r.stdout:
    results.append(fail("docker exec 输出丢失", repr(r.stdout)))
else:
    ok("docker exec — 输出正确")
    results.append(True)

# ── 3. docker cp (写入 + 读出) ────────────────────────────────────────────────
print("3. docker cp")
with tempfile.TemporaryDirectory() as td:
    src = Path(td) / "test-cp.txt"
    src.write_text("docker-cp-test-content-12345")
    # 写入容器
    r = run(["docker", "cp", str(src), "books:/tmp/test-cp.txt"])
    if r.returncode != 0:
        results.append(fail("docker cp 写入失败", r.stderr.strip()))
    else:
        # 从容器读出
        dst = Path(td) / "out.txt"
        r2 = run(["docker", "cp", "books:/tmp/test-cp.txt", str(dst)])
        if r2.returncode != 0:
            results.append(fail("docker cp 读出失败", r2.stderr.strip()))
        elif dst.read_text() != "docker-cp-test-content-12345":
            results.append(fail("docker cp 内容不一致", repr(dst.read_text())))
        else:
            ok("docker cp 写入 + 读出 — 内容一致")
            results.append(True)

# ── 4. zspace docker logs ─────────────────────────────────────────────────────
print("4. zspace docker logs")
r = run(["zspace", "docker", "logs", "books", "--tail", "5"])
if r.returncode != 0:
    results.append(fail("zspace docker logs", r.stderr.strip()))
elif not r.stdout.strip():
    results.append(fail("logs 返回空"))
else:
    lines = r.stdout.strip().splitlines()
    ok(f"zspace docker logs — {len(lines)} 行")
    results.append(True)

# ── 5. zspace docker inspect ──────────────────────────────────────────────────
print("5. zspace docker inspect")
r = run(["zspace", "docker", "inspect", "books"])
if r.returncode != 0:
    results.append(fail("zspace docker inspect", r.stderr.strip()))
else:
    try:
        d = json.loads(r.stdout)
        # zdocker/container_info 可能返回 dict 或 list[dict]
        if isinstance(d, list):
            d = d[0]
        cid = d.get("Id", "")[:12]
        ok(f"zspace docker inspect — Id={cid}")
        results.append(True)
    except Exception as e:
        results.append(fail("inspect JSON 解析失败", str(e)))

# ── 结果 ──────────────────────────────────────────────────────────────────────
passed = sum(1 for x in results if x is True)
total  = len(results)
print(f"\n{'='*40}")
print(f"通过 {passed}/{total}")
sys.exit(0 if passed == total else 1)
