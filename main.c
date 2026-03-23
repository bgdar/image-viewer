#include "SDL2/SDL.h"
#include <SDL2/SDL_events.h>
#include <SDL2/SDL_pixels.h>
#include <SDL2/SDL_rect.h>
#include <SDL2/SDL_stdinc.h>
#include <SDL2/SDL_surface.h>
#include <SDL2/SDL_timer.h>
#include <SDL2/SDL_video.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

int main() {

  FILE *in = stdin;
  char *pthroway = calloc(1000, sizeof(char));

  // baca bari file .ppm untuk mendapatkan informasi yang bisa di gunakan
  // read bari pertama ( spesifikasi p3 atau p6)
  fgets(pthroway, 1000, in);
  // baca baris selanjutnya ( command  )
  fgets(pthroway, 1000, in);

  // baca baris 3 selanjutnya ( dimenasi width / heigth  )
  char *pdimension = calloc(1000, sizeof(char));
  fgets(pdimension, 1000, in);

  // baca baris ke 4 ( color value - ignore it)
  fgets(pthroway, 1000, in);
  free(pthroway);

  int WIDTH = -1;
  int HEIGTH = -1;
  // ambil with/heigth , dari file  untuk di gunakan
  sscanf(pdimension, "%d %d\n", &WIDTH, &HEIGTH);
  free(pdimension);

  printf("width : %d , heigth : %d", WIDTH, HEIGTH);

  // flags  0 : untuk simple windows aja gak perlu yang lain makanya 0
  SDL_Window *window =
      SDL_CreateWindow("Image Views", SDL_WINDOWPOS_CENTERED,
                       SDL_WINDOWPOS_CENTERED, WIDTH, HEIGTH, 0);
  // penambahan warna
  SDL_Surface *psurface = SDL_GetWindowSurface(window);

  SDL_Rect pixel = (SDL_Rect){0, 0, 1, 1}; // 1 pixel
  Uint32 color = 0;
  for (int y = 0; y < HEIGTH; y++) {
    for (int x = 0; x < WIDTH; x++) {
      Uint32 r, g, b; // rgb
      // getchar() : ambil 1 1 karacter tunggal , untuk di tampilakan
      r = (char)getchar();
      g = (char)getchar();
      b = (char)getchar();
      // printf("r :%c , g : %c , b : %c ", r, g, b);

      color = SDL_MapRGB(psurface->format, r, g, b);

      // update setiap pixel
      pixel.x = x;
      pixel.y = y;

      SDL_FillRect(psurface, &pixel, color);
    }
  }

  SDL_UpdateWindowSurface(window); // update surface nya

  // handle running
  // SDL_Delay(5000); // running sebentar atau delay

  int running = SDL_TRUE;
  while (running) {
    SDL_Event event;
    while (SDL_PollEvent(&event)) {

      if (event.type == SDL_QUIT) {

        running = SDL_FALSE;
      }
    }
  }
  return EXIT_SUCCESS;
}
