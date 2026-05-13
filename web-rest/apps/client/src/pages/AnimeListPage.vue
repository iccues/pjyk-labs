<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";

import { getAnimeList } from "@/api/anime";
import AnimeFilter from "@/components/AnimeFilter.vue";
import AnimeList from "@/components/AnimeList.vue";
import { useAnimeListHead } from "@/composables/useAnimeListHead";
import { useAnimeListQuery } from "@/composables/useAnimeListQuery";

const { animeListParams, filtersModel, handlePageChange } = useAnimeListQuery();

const { data, isFetching, error } = useQuery({
  queryKey: ["anime-list", animeListParams],
  queryFn: ({ signal }) => {
    return getAnimeList(animeListParams.value, signal);
  },
});

// 动态 SEO 配置
useAnimeListHead(animeListParams);
</script>

<template>
  <div class="mx-auto max-w-[1400px] p-5">
    <!-- 筛选器 -->
    <AnimeFilter v-model="filtersModel" />

    <AnimeList
      :animeList="data"
      :isFetching="isFetching"
      :error="error"
      v-on:page-change="handlePageChange"
    />
  </div>
</template>
