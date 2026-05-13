export interface Title {
  titleNative: string;
  titleRomaji?: string;
  titleEn?: string;
  titleCn?: string;
}

export interface Anime {
  animeId: number;
  title: Title;
  coverImage: string;
  averageScore: number;
  popularity?: number;
}

export interface AnimeDetail {
  animeId: number;
  title: Title;
  coverImage: string;
  averageScore: number;
  startDate?: string;
  popularity?: number;
  mappings?: MappingItem[];
}

export interface MappingItem {
  mappingId: string | number;
  sourcePlatform: string;
  platformId: string;
  rawScore: number;
  normalizedScore: number;
  rawPopularity: number;
  normalizedPopularity: number;
}

export interface PageInfo {
  size: number;
  number: number;
  totalElements: number;
  totalPages: number;
}

export interface AnimePage {
  content: Anime[];
  pageInfo: PageInfo;
}

// --- 请求参数接口 ---

export type Season = "WINTER" | "SPRING" | "SUMMER" | "FALL";

export type SortBy = "SCORE" | "POPULARITY";

export interface GetAnimeListParams {
  year?: number;
  season?: Season;
  pageNumber?: number;
  pageSize?: number;
  sortBy?: SortBy;
}

export interface GetAnimeListBySearchParams {
  keyword?: string;
  pageNumber?: number;
  pageSize?: number;
}
