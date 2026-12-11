<script lang="ts">
	import { ui } from '#lib/style.ts';
</script>

<h1 class="mb-6 {ui.h1}">About Hyper</h1>

<p class="max-w-2xl text-soft">Hyper is a self-hosted tracker for the release dates of movies, series and games.</p>

<h2 class="mt-8 mb-4 {ui.h2}">Data sources</h2>

<section class="mb-3 flex max-w-2xl items-center gap-4 {ui.panel}">
	<a href="https://www.themoviedb.org/" rel="noopener" target="_blank" class="shrink-0">
		<img src="/tmdb.svg" alt="The Movie Database (TMDB)" class="h-4 w-auto" />
	</a>
	<p class="text-sm text-soft">
		Movie and series data and images come from <a href="https://www.themoviedb.org/" rel="noopener" target="_blank" class="text-action hover:underline">The Movie Database (TMDB)</a>.
		This product uses TMDB and the TMDB APIs but is not endorsed, certified, or otherwise approved by TMDB.
	</p>
</section>

<section class="flex max-w-2xl items-center gap-4 {ui.panel}">
	<p class="text-sm text-soft">
		Game data and images come from <a href="https://www.igdb.com/" rel="noopener" target="_blank" class="text-action hover:underline">IGDB.com</a>.
		This product is not endorsed by IGDB or Twitch.
	</p>
</section>

<p class="mt-8 text-sm"><a href="/design" class="text-action hover:underline">Design reference</a></p>
