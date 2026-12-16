#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (1100x640) com PIL.
Grafite lima: blogroll em nós ligados + calendário de posts.
Números reais da demo (lidos de `./bin/ara247 demo`)."""
import json, math, os, subprocess
from PIL import Image, ImageDraw, ImageFont
RAIZ = os.path.join(os.path.dirname(__file__), ".."); L, A = 1100, 640

def fonte(t, b=False):
    nome = "DejaVuSans-Bold.ttf" if b else "DejaVuSans.ttf"
    for pasta in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        if os.path.exists(pasta + nome):
            return ImageFont.truetype(pasta + nome, t)
    return ImageFont.load_default()

def demo():
    saida = subprocess.run([os.path.join(RAIZ, "bin", "ara247"), "demo"],
                           capture_output=True, text=True, check=True)
    return json.loads(saida.stdout)

def cena(d, pulso):
    img = Image.new("RGB", (L, A), (23, 26, 18)); dr = ImageDraw.Draw(img, "RGBA")
    dr.ellipse([-260, -300, 480, 260], fill=(54, 83, 20, 130))
    dr.text((40, 28), "ARA 247 · Blogs em Rede", font=fonte(33, True),
            fill=(236, 252, 203))
    dr.text((42, 72), "blogroll em nós · calendário de posts — 127.0.0.1:2470",
            font=fonte(17), fill=(163, 230, 53))
    # rede de nós
    dr.rounded_rectangle([40, 112, 700, 452], 24, fill=(217, 249, 157, 14),
                         outline=(163, 230, 53, 80))
    cx, cy, raio = 370, 282, 128
    pos = {}
    for i, b in enumerate(d["blogs"]):
        ang = 2 * math.pi * i / len(d["blogs"]) - math.pi / 2
        pos[b["nome"]] = (cx + raio * math.cos(ang), cy + raio * math.sin(ang))
    for a in d["arestas"]:
        x1, y1 = pos[a["de"]]; x2, y2 = pos[a["para"]]
        cor = (163, 230, 53, 200) if a["reciproca"] else (251, 191, 36, 200)
        dr.line([x1, y1, x2, y2], fill=cor, width=3)
    for b in d["blogs"]:
        x, y = pos[b["nome"]]; r = 34 + b["posts"] * 5 + (pulso if not b["parado"] else 0)
        cor = (248, 113, 113) if b["parado"] else (163, 230, 53)
        dr.ellipse([x - r, y - r, x + r, y + r], fill=(26, 46, 5),
                   outline=cor, width=3)
        nome = " ".join(b["nome"].split()[:2])
        tw = dr.textlength(nome, font=fonte(15, True))
        dr.text((x - tw / 2, y - 18), nome, font=fonte(15, True),
                fill=(236, 252, 203))
        rotulo = f"{b['posts']} posts"
        tw = dr.textlength(rotulo, font=fonte(13))
        dr.text((x - tw / 2, y + 4), rotulo, font=fonte(13),
                fill=(190, 242, 100))
    # saúde
    dr.rounded_rectangle([724, 112, 1060, 452], 24, fill=(217, 249, 157, 14),
                         outline=(163, 230, 53, 80))
    dr.text((752, 134), "SAÚDE DA REDE", font=fonte(15, True),
            fill=(163, 230, 53))
    dr.text((748, 158), str(d["saude"]), font=fonte(92, True),
            fill=(163, 230, 53))
    dr.text((752, 268), f"reciprocidade {d['reciprocidade_pct']}%",
            font=fonte(19, True), fill=(236, 252, 203))
    dr.text((752, 300), f"{d['total_blogs']} blogs · {d['total_posts']} posts",
            font=fonte(17), fill=(217, 249, 157))
    y = 344
    for nome in d["parados"]:
        dr.text((752, y), f"parado: {nome}", font=fonte(16, True),
                fill=(252, 165, 165)); y += 28
    for nome in d["descobertos"]:
        dr.text((752, y), f"descoberto: {nome}", font=fonte(16, True),
                fill=(251, 191, 36)); y += 28
    # calendário
    dr.rounded_rectangle([40, 468, 1060, 604], 24, fill=(217, 249, 157, 12),
                         outline=(163, 230, 53, 70))
    dr.text((68, 486), "Calendário de posts — últimas 12 semanas",
            font=fonte(19, True), fill=(236, 252, 203))
    x0, y0, passo = 68, 526, 23
    for i, dia in enumerate(d["calendario"]):
        x = x0 + (i % 42) * passo
        y = y0 + (i // 42) * passo
        cor = (255, 255, 255, 26) if not dia["posts"] else (132, 204, 22)
        dr.rounded_rectangle([x, y, x + 17, y + 17], 4, fill=cor)
    return img

def main():
    d = demo()
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(d, 1).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(d, i % 3) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("print.png e demo.gif gerados (1100x640, 12 quadros)")

if __name__ == "__main__":
    main()
