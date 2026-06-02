import type {
  AnimeDetail,
  AnimePage,
  GetAnimeListBySearchParams,
  GetAnimeListParams,
} from "@/types/anime";

import { publicClient } from "./request";

export async function getAnimeList(params: GetAnimeListParams, signal?: AbortSignal) {
  const response = await publicClient.get<AnimePage>("/api/v1/anime", { params, signal });
  return response.data;
}

export async function getAnimeListBySearch(
  params: GetAnimeListBySearchParams,
  signal?: AbortSignal,
) {
  const response = await publicClient.get<AnimePage>("/api/v1/anime/search", { params, signal });
  return response.data;
}

export async function getAnimeDetail(animeId: number, signal?: AbortSignal) {
  const response = await publicClient.get<AnimeDetail>(`/api/v1/anime/${animeId}`, { signal });
  return response.data;
}
