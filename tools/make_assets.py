#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): fábrica de manequins
com esteira, bonecos de molde saindo carimbados FICTÍCIO e etiquetas kraft.
No GIF, os manequins avançam pela esteira."""
from PIL import Image, ImageDraw, ImageFont
import os

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 820, 460


def fonte(tam, negrito=False):
    nomes = ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
             else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
             "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
    for n in nomes:
        if os.path.exists(n):
            return ImageFont.truetype(n, tam)
    return ImageFont.load_default()


PAREDE = (143, 163, 155)
METAL = (55, 71, 79)
ESCURO = (38, 50, 56)
AMARELO = (242, 194, 48)
KRAFT = (230, 211, 167)
VERMELHO = (179, 38, 30)
CORES_BONECO = [(200, 178, 138), (168, 191, 178), (217, 160, 91), (157, 180, 192)]
ETIQUETAS = [("André Cardoso", "587.702.580-58", "Fortaleza/CE"),
             ("João Ignácio", "243.758.874-43", "Manaus/AM"),
             ("Tomás Monteiro", "009.739.856-07", "Campinas/SP")]


def boneco(d, cx, base_y, cor):
    # cabeça, pescoço, tronco trapezoidal, haste e base de manequim
    d.ellipse([cx - 20, base_y - 168, cx + 20, base_y - 118], fill=cor, outline=ESCURO, width=3)
    d.rectangle([cx - 8, base_y - 120, cx + 8, base_y - 106], fill=cor, outline=ESCURO, width=3)
    d.polygon([(cx - 30, base_y - 106), (cx + 30, base_y - 106),
               (cx + 42, base_y - 34), (cx - 42, base_y - 34)], fill=cor, outline=ESCURO)
    d.line([(cx - 30, base_y - 106), (cx - 42, base_y - 34)], fill=ESCURO, width=3)
    d.line([(cx + 30, base_y - 106), (cx + 42, base_y - 34)], fill=ESCURO, width=3)
    d.rectangle([cx - 4, base_y - 34, cx + 4, base_y - 8], fill=ESCURO)
    d.ellipse([cx - 38, base_y - 12, cx + 38, base_y], fill=ESCURO)
    # carimbo
    d.rectangle([cx + 8, base_y - 84, cx + 74, base_y - 60], outline=VERMELHO, width=3)
    d.text((cx + 41, base_y - 72), "FICTÍCIO", font=fonte(11, True), fill=VERMELHO, anchor="mm")


def cena(quadro=0):
    img = Image.new("RGB", (W, H), PAREDE)
    d = ImageDraw.Draw(img)
    # tijolos da parede da fábrica
    for y in range(0, H, 46):
        d.line([0, y, W, y], fill=(128, 148, 140), width=2)
    # placa de metal parafusada
    d.rectangle([150, 16, 670, 86], fill=METAL, outline=ESCURO, width=4)
    for x in (168, 652):
        d.ellipse([x - 8, 24, x + 8, 40], fill=(207, 216, 220), outline=ESCURO, width=2)
    d.text((410, 44), "FÁBRICA DE MANEQUINS", font=fonte(27, True), fill=(236, 229, 211), anchor="mm")
    d.text((410, 70), "ARA 752 · dados de teste 100% fictícios · seed 752",
           font=fonte(14), fill=AMARELO, anchor="mm")
    # estações
    estacoes = ["1 MOLDE", "2 MONTAGEM", "3 ETIQUETA", "4 INSPEÇÃO"]
    for i, nome in enumerate(estacoes):
        x = 40 + i * 188
        d.rectangle([x, 104, x + 184, 130], fill=(84, 110, 122), outline=ESCURO, width=2)
        d.text((x + 92, 117), nome, font=fonte(13, True), fill=(236, 229, 211), anchor="mm")
    # manequins avançando na esteira (deslocamento por quadro, com volta)
    base_y = 316
    for i in range(4):
        cx = 80 + ((i * 185 + quadro * 22) % 650)
        boneco(d, cx, base_y, CORES_BONECO[i])
    # esteira com roletes
    d.rectangle([24, 318, 796, 352], fill=ESCURO)
    d.rectangle([24, 318, 796, 326], fill=AMARELO)
    for x in range(46, 790, 36):
        d.ellipse([x - 8, 330, x + 8, 346], fill=(236, 229, 211), outline=(120, 144, 156), width=2)
    # etiquetas kraft penduradas
    for i, (nome, cpf, cidade) in enumerate(ETIQUETAS):
        x = 56 + i * 252
        d.line([x + 110, 360, x + 118, 380], fill=(109, 76, 47), width=3)
        d.rectangle([x, 378, x + 224, 446], fill=KRAFT, outline=(169, 143, 87), width=2)
        d.ellipse([x + 103, 384, x + 117, 398], fill=PAREDE, outline=(169, 143, 87), width=3)
        d.text((x + 112, 408), nome, font=fonte(15, True), fill=ESCURO, anchor="mm")
        d.text((x + 112, 426), f"CPF fictício {cpf}", font=fonte(11), fill=(93, 74, 47), anchor="mm")
        d.text((x + 112, 441), cidade, font=fonte(11), fill=(93, 74, 47), anchor="mm")
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(quadro=3).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(q) for q in range(14)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=180, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
