#!/usr/bin/env python3
"""Vundu_USBKey windows (big buttons, easy to read). Needs python3-tk.

  ui.py pin  --title T [--confirm] [--tries N]   prints the 4 digits, exit 0; exit 1 = cancelled
  ui.py pick --title T --text T IMAGE=LABEL ...  prints the LABEL clicked, exit 0; exit 1 = cancelled
  ui.py approve --action A --site S [--user U] --image F [--timeout 60]   exit 0 = Yes, 1 = No/time out
  ui.py info TEXT
"""
import argparse
import sys
import tkinter as tk

BG, FG, GREEN, RED = "#14161f", "#f2f2f7", "#2e9e5b", "#b8433f"
FONT = ("DejaVu Sans", 14)
BIG = ("DejaVu Sans", 26, "bold")


def window(title):
    root = tk.Tk()
    root.title(title)
    root.configure(bg=BG)
    root.attributes("-topmost", True)
    root.resizable(False, False)
    root.protocol("WM_DELETE_WINDOW", lambda: finish(root, 1))
    root.bind("<Escape>", lambda e: finish(root, 1))
    return root


def finish(root, code):
    root.result = code
    root.destroy()


def center(root):
    root.update_idletasks()
    w, h = root.winfo_width(), root.winfo_height()
    root.geometry("+%d+%d" % ((root.winfo_screenwidth() - w) // 2, (root.winfo_screenheight() - h) // 3))
    root.lift()
    root.focus_force()


def run(root):
    root.result = 1
    center(root)
    root.mainloop()
    return root.result


def label(root, text, font=FONT, fg=FG, **kw):
    return tk.Label(root, text=text, font=font, fg=fg, bg=BG, wraplength=420, justify="center", **kw)


def ask_digits(title, prompt, tries):
    """One keypad round. Returns the 4 digits or None."""
    root = window(title)
    entered = []
    out = {}
    label(root, prompt, ("DejaVu Sans", 16, "bold")).pack(padx=30, pady=(20, 6))
    if tries is not None:
        label(root, "%d tries left" % tries, FONT, "#c9a227" if tries < 3 else "#9aa0b4").pack()
    dots = label(root, "○ ○ ○ ○", BIG)
    dots.pack(pady=10)

    def refresh():
        dots.config(text=" ".join("●" if i < len(entered) else "○" for i in range(4)))

    def press(d):
        if len(entered) < 4:
            entered.append(d)
            refresh()
        if len(entered) == 4:
            out["pin"] = "".join(entered)
            root.after(150, lambda: finish(root, 0))

    def back():
        if entered:
            entered.pop()
            refresh()

    pad = tk.Frame(root, bg=BG)
    pad.pack(padx=30, pady=10)
    keys = ["1", "2", "3", "4", "5", "6", "7", "8", "9", "⌫", "0", "✕"]
    for i, k in enumerate(keys):
        cmd = back if k == "⌫" else (lambda: finish(root, 1)) if k == "✕" else (lambda d=k: press(d))
        tk.Button(pad, text=k, font=BIG, width=3, height=1, command=cmd, bg="#262a3a", fg=FG,
                  activebackground="#3a4060", activeforeground=FG, relief="flat").grid(row=i // 3, column=i % 3, padx=6, pady=6)
    for d in "0123456789":
        root.bind(d, lambda e, d=d: press(d))
    root.bind("<BackSpace>", lambda e: back())
    label(root, "").pack(pady=4)
    code = run(root)
    return out.get("pin") if code == 0 else None


def cmd_pin(a):
    if a.confirm:
        while True:
            first = ask_digits(a.title, "Choose a 4-digit PIN", None)
            if first is None:
                return 1
            second = ask_digits(a.title, "Type the same PIN again", None)
            if second is None:
                return 1
            if first == second:
                print(first)
                return 0
            show_info("The two PINs were different. Try again.")
    pin = ask_digits(a.title, "Type your 4-digit PIN", a.tries)
    if pin is None:
        return 1
    print(pin)
    return 0


def cmd_pick(a):
    root = window(a.title)
    label(root, a.text, ("DejaVu Sans", 16, "bold")).pack(padx=20, pady=(16, 8))
    grid = tk.Frame(root, bg=BG)
    grid.pack(padx=16, pady=8)
    chosen = {}
    keep = []
    cols = 3
    for i, item in enumerate(a.items):
        path, _, name = item.partition("=")
        img = tk.PhotoImage(file=path)
        keep.append(img)
        b = tk.Button(grid, image=img, bd=4, relief="flat", bg=BG, activebackground="#3a4060",
                      command=lambda n=name: (chosen.update(v=n), finish(root, 0)))
        b.grid(row=i // cols, column=i % cols, padx=6, pady=6)
    tk.Button(root, text="Cancel", font=FONT, command=lambda: finish(root, 1), bg="#262a3a", fg=FG, relief="flat").pack(pady=(4, 14))
    code = run(root)
    if code == 0:
        print(chosen["v"])
    return code


def cmd_approve(a):
    root = window("Vundu USBKey")
    label(root, a.action, ("DejaVu Sans", 15)).pack(padx=30, pady=(18, 0))
    label(root, a.site, ("DejaVu Sans", 24, "bold")).pack(padx=30, pady=(2, 0))
    if a.user:
        label(root, a.user, FONT, "#9aa0b4").pack()
    img = tk.PhotoImage(file=a.image)
    tk.Label(root, image=img, bg=BG, bd=0).pack(padx=30, pady=12)
    left = {"n": a.timeout}
    timer = label(root, "", FONT, "#9aa0b4")
    timer.pack()

    def tick():
        timer.config(text="No answer in %d seconds" % left["n"])
        if left["n"] <= 0:
            finish(root, 1)
            return
        left["n"] -= 1
        root.after(1000, tick)

    row = tk.Frame(root, bg=BG)
    row.pack(pady=16)
    tk.Button(row, text="Yes", font=BIG, width=6, command=lambda: finish(root, 0), bg=GREEN, fg="white",
              activebackground="#37b86c", relief="flat").pack(side="left", padx=12)
    tk.Button(row, text="No", font=BIG, width=6, command=lambda: finish(root, 1), bg=RED, fg="white",
              activebackground="#d4524d", relief="flat").pack(side="left", padx=12)
    root.bind("<Return>", lambda e: finish(root, 0))
    tick()
    return run(root)


def show_info(text):
    root = window("Vundu USBKey")
    label(root, text, ("DejaVu Sans", 16)).pack(padx=30, pady=24)
    tk.Button(root, text="OK", font=FONT, width=8, command=lambda: finish(root, 0), bg="#262a3a", fg=FG, relief="flat").pack(pady=(0, 20))
    root.bind("<Return>", lambda e: finish(root, 0))
    root.after(15000, lambda: finish(root, 0))
    run(root)


def main():
    p = argparse.ArgumentParser()
    sub = p.add_subparsers(dest="cmd", required=True)
    s = sub.add_parser("pin"); s.add_argument("--title", default="Vundu USBKey"); s.add_argument("--confirm", action="store_true"); s.add_argument("--tries", type=int)
    s = sub.add_parser("pick"); s.add_argument("--title", default="Vundu USBKey"); s.add_argument("--text", default="Click your picture"); s.add_argument("items", nargs="+")
    s = sub.add_parser("approve"); s.add_argument("--action", required=True); s.add_argument("--site", required=True); s.add_argument("--user", default=""); s.add_argument("--image", required=True); s.add_argument("--timeout", type=int, default=60)
    s = sub.add_parser("info"); s.add_argument("text")
    a = p.parse_args()
    if a.cmd == "info":
        show_info(a.text)
        return 0
    return {"pin": cmd_pin, "pick": cmd_pick, "approve": cmd_approve}[a.cmd](a)


if __name__ == "__main__":
    sys.exit(main())
