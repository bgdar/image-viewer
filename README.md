<h1 align="center">
Image Viewer

</h1>

> Menampilkan Img

- only format .ppm : karena format ini bisa mendapatkan informasi lebar , warna da header denga mudah ( format gambar yang trasparan )

### Tech

- SDL2 : untuk GUI nya

### Execut

```bash
# running program with other information
gcc -Wall -Wextra -g -o iv main.c `sdl2-config --cflags --libs`


# pass image ke execute
cat windows.ppm | ./iv
```

- `sdl2-config --cflags --libs` : linked librry nya atau memanggil untuk di gunakna di project ni

### Knowlage

1. `ppm` Format
   Format file PPM (Portable Pixmap) adalah format penyimpanan gambar
   raster sederhana yang berfokus pada portabilitas dan kemudahan
   pengkodean,sering digunakan dalam pemrograman grafis.File ini menyimpan informasi gambar, termasuk lebar, tinggi, nilai warna maksimum,
   dan data piksel (merah, hijau, biru) dalam teks ASCII (P3) atau biner (P6)
   -> https://netpbm.sourceforge.net/doc/ppm.html

![PPM Image View](./ppm-view.png) 

### Reference :

-> Youtube : @HirschDaniel
