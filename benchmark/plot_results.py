"""Строит диаграммы по results_sync.json и results_load.json."""
import json

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt  # noqa: E402

plt.rcParams.update({"font.family": "DejaVu Sans", "font.size": 11})


def style(ax):
    ax.spines[["top", "right"]].set_visible(False)
    ax.grid(axis="y", alpha=0.3)
    ax.set_axisbelow(True)


# --- объём синхронизации ---
sync = json.load(open("results_sync.json", encoding="utf-8"))["results"]
ns = [r["announcements"] for r in sync]
x = range(len(ns))
series = [
    ("Полная выгрузка", [r["full"]["raw"] / 1024 for r in sync], "#94a3b8"),
    ("Полная, gzip", [r["full"]["gzip"] / 1024 for r in sync], "#2563eb"),
    ("Дельта, gzip", [r["delta_new_announcement"]["gzip"] / 1024 for r in sync], "#16a34a"),
]
fig, ax = plt.subplots(figsize=(8, 4.2), dpi=200)
w = 0.27
for i, (label, vals, color) in enumerate(series):
    pos = [j + (i - 1) * w for j in x]
    ax.bar(pos, vals, width=w, color=color, label=label)
    for p, v in zip(pos, vals):
        ax.text(p, v * 1.08, (f"{v:.1f}" if v < 10 else f"{v:.0f}").replace(".", ","), ha="center", va="bottom", fontsize=8)
ax.set_yscale("log")
ax.set_xticks(list(x), [f"{n} объявл." for n in ns])
ax.set_ylabel("Объём ответа, КБ (логарифмическая шкала)")
ax.legend(frameon=False, loc="upper left")
style(ax)
fig.tight_layout()
fig.savefig("sync_payload.png")

# --- повторное открытие ---
load = json.load(open("results_load.json", encoding="utf-8"))["results"]
profiles = list(dict.fromkeys(r["profile"] for r in load))
names = {"spa": "Без офлайн-слоя", "pwa": "PWA, есть сеть", "offline": "PWA, нет сети"}
colors = {"spa": "#94a3b8", "pwa": "#2563eb", "offline": "#16a34a"}
plabel = {"mobile-3g": "Мобильная сеть\n(RTT 300 мс, 1,6 Мбит/с)", "4g": "4G\n(RTT 60 мс, 9 Мбит/с)"}
fig, ax = plt.subplots(figsize=(8, 4.2), dpi=200)
w = 0.27
for i, sc in enumerate(["spa", "pwa", "offline"]):
    vals = [next(r["median_ms"] for r in load if r["profile"] == p and r["scenario"] == sc) for p in profiles]
    pos = [j + (i - 1) * w for j in range(len(profiles))]
    ax.bar(pos, vals, width=w, color=colors[sc], label=names[sc])
    for p, v in zip(pos, vals):
        ax.text(p, v + 20, str(v), ha="center", va="bottom", fontsize=9)
ax.set_xticks(range(len(profiles)), [plabel.get(p, p) for p in profiles])
ax.set_ylabel("Время до показа расписания, мс")
ax.legend(frameon=False)
style(ax)
fig.tight_layout()
fig.savefig("page_load.png")
print("Сохранены sync_payload.png и page_load.png")
