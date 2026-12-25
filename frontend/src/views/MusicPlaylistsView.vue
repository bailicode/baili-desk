<script setup lang="ts">
/**
 * 音乐歌单页：切换「我创建的 / 我收藏的」→ 封面网格 → 歌单详情 →「播放全部」。
 *
 * 曲目按云端顺序交给播放器 store 填入本地播放队列；队列的排序只发生在前端，
 * 不影响账号云端歌单（见 GLOSSARY.md）。失败文案来自 Go 绑定边界，
 * 前端不上抛原始错误、不白屏，且状态不只靠颜色表达。
 */
import { computed, ref, shallowRef, watch } from 'vue'
import { ArrowLeft, Box, Headset, Refresh, VideoPlay, WarningFilled } from '@element-plus/icons-vue'

import { musicPlayAll, musicPlaylistDetail, musicPlaylists } from '@/api/backend'
import { useTabActive } from '@/composables/useTabActive'
import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import MusicLikeButton from '@/components/MusicLikeButton.vue'
import { musicCoverThumb } from '@/utils/music-cover'
import { useThemeStore } from '@/stores/theme'
import {
  MUSIC_PLAYLIST_KIND,
  MUSIC_REASON,
  isMusicErrorReason,
  needsMusicLogin,
  type MusicPlaylist,
  type MusicPlaylistDetailResult,
  type MusicPlaylistsResult,
} from '@/types/music'
import { extractCoverAccent } from '@/utils/musicAccent'
import { formatDuration } from '@/utils/musicFormat'
import { resolvePlayAllOutcome } from '@/utils/musicPlaylists'

const { t } = useI18n()
const player = useMusicPlayerStore()
const theme = useThemeStore()

const kinds = computed(() => [
  { value: MUSIC_PLAYLIST_KIND.CREATED, label: t('music.playlists.created') },
  { value: MUSIC_PLAYLIST_KIND.COLLECTED, label: t('music.playlists.collected') },
])

const kind = ref<string>(MUSIC_PLAYLIST_KIND.CREATED)
const loading = ref(false)
let loadedAuthRevision = player.authRevision
const errorText = ref('')
const listResult = shallowRef<MusicPlaylistsResult>({ playlists: [], reason: '', message: '' })
const detail = shallowRef<MusicPlaylistDetailResult | null>(null)
const detailLoading = ref(false)
const detailError = ref('')
const playAllLoading = ref(false)
const playingPlaylistId = ref<string | null>(null)
const playNotice = ref('')
const playNoticeReason = ref('')
const cardAccent = ref('')

const showListError = computed(() => isMusicErrorReason(listResult.value.reason))
const showDetailError = computed(() => isMusicErrorReason(detail.value?.reason ?? ''))
const needLogin = computed(
  () => needsMusicLogin(listResult.value.reason) || needsMusicLogin(detail.value?.reason ?? ''),
)

/** 封面取色：详情页大封面给局部辉光；跨域或失败时回退品牌色。 */
watch(
  [() => detail.value?.playlist.cover_url || '', () => theme.resolved],
  async ([url]) => {
    if (!url) {
      cardAccent.value = ''
      return
    }
    cardAccent.value = (await extractCoverAccent(url, theme.resolved === 'dark')) || ''
  },
)

async function loadPlaylists(): Promise<void> {
  detail.value = null
  detailError.value = ''
  playNotice.value = ''
  playNoticeReason.value = ''
  loading.value = true
  errorText.value = ''
  loadedAuthRevision = player.authRevision
  try {
    const res = await musicPlaylists(kind.value)
    listResult.value = res
    if (showListError.value) errorText.value = res.message || t('music.playlists.loadFailed')
  } catch {
    errorText.value = t('music.playlists.networkFailed')
    listResult.value = { playlists: [], reason: MUSIC_REASON.UNAVAILABLE, message: '' }
  } finally {
    loading.value = false
  }
}

function switchKind(value: string): void {
  if (kind.value === value) return
  kind.value = value
  playNotice.value = ''
  playNoticeReason.value = ''
  void loadPlaylists()
}

async function openPlaylist(playlist: MusicPlaylist): Promise<void> {
  detailLoading.value = true
  detailError.value = ''
  playNotice.value = ''
  playNoticeReason.value = ''
  try {
    const res = await musicPlaylistDetail(playlist.id)
    detail.value = res
    if (showDetailError.value) detailError.value = res.message || t('music.discover.detailLoadFailed')
  } catch {
    const fallbackMsg = t('music.discover.detailNetworkFailed')
    detail.value = {
      playlist,
      tracks: [],
      reason: MUSIC_REASON.UNAVAILABLE,
      message: fallbackMsg,
    }
    detailError.value = fallbackMsg
  } finally {
    detailLoading.value = false
  }
}

function backToList(): void {
  detail.value = null
  detailError.value = ''
  playNotice.value = ''
  playNoticeReason.value = ''
}

/** 列表卡片封面播放图标：直接播放整张歌单，不进入详情页。 */
async function playPlaylistDirect(playlist: MusicPlaylist): Promise<void> {
  if (!playlist.id || playAllLoading.value) return
  playAllLoading.value = true
  playingPlaylistId.value = playlist.id
  playNotice.value = ''
  playNoticeReason.value = ''
  try {
    const res = await musicPlayAll(playlist.id)
    const outcome = resolvePlayAllOutcome(res, {
      playFailedMessage: t('music.player.playFailed'),
      emptyMessage: t('music.common.emptyPlaylist'),
    })
    if (!outcome.ok) {
      playNotice.value = outcome.notice
      playNoticeReason.value = outcome.reason
      return
    }
    await player.playAll(outcome.tracks)
    if (outcome.notice) {
      playNotice.value = outcome.notice
      playNoticeReason.value = outcome.reason
    }
  } catch {
    playNotice.value = t('music.player.playFailed')
    playNoticeReason.value = MUSIC_REASON.UNAVAILABLE
  } finally {
    playAllLoading.value = false
    playingPlaylistId.value = null
  }
}

/** 播放全部：曲目按云端顺序填入播放队列并播放首曲；队列是本地状态。 */
async function playAllTracks(): Promise<void> {
  const id = detail.value?.playlist.id
  if (!id || playAllLoading.value) return
  playAllLoading.value = true
  playingPlaylistId.value = id
  detailError.value = ''
  try {
    const res = await musicPlayAll(id)
    const outcome = resolvePlayAllOutcome(res, {
      playFailedMessage: t('music.player.playFailed'),
      emptyMessage: t('music.common.emptyPlaylist'),
    })
    if (!outcome.ok) {
      detailError.value = outcome.notice
      return
    }
    await player.playAll(outcome.tracks)
    if (outcome.notice) detailError.value = outcome.notice
  } catch {
    detailError.value = t('music.player.playFailed')
  } finally {
    playAllLoading.value = false
    playingPlaylistId.value = null
  }
}

function isCurrent(id: string): boolean {
  return player.currentTrack?.id === id
}

function openLogin(): void {
  player.openLoginDialog()
}

function reloadAfterAuthChange(): void {
  if (detail.value && showDetailError.value) {
    loadedAuthRevision = player.authRevision
    void openPlaylist(detail.value.playlist)
    return
  }
  void loadPlaylists()
}

const tabActive = useTabActive((active) => {
  if (active && player.authRevision !== loadedAuthRevision && !loading.value && !detailLoading.value) {
    reloadAfterAuthChange()
  }
})

watch(
  () => player.authRevision,
  () => {
    if (tabActive.value && !loading.value && !detailLoading.value) {
      reloadAfterAuthChange()
    }
  },
)

void loadPlaylists()
</script>

<template>
  <div class="music-playlists" :aria-label="t('music.playlists.aria')">
    <header class="page-head">
      <div>
        <h1 class="page-title">{{ t('music.playlists.title') }}</h1>
        <p class="page-sub">{{ t('music.playlists.subtitle') }}</p>
      </div>
      <div v-if="!detail" class="music-segment" role="group" :aria-label="t('music.playlists.kindAria')">
        <button
          v-for="opt in kinds"
          :key="opt.value"
          class="music-segment-btn"
          type="button"
          :class="{ 'is-active': kind === opt.value }"
          :aria-pressed="kind === opt.value"
          @click="switchKind(opt.value)"
        >{{ opt.label }}</button>
      </div>
    </header>

    <!-- 详情视图 -->
    <section v-if="detail" class="detail-view" :style="{ '--card-accent': cardAccent || undefined }">
      <button class="back-btn" type="button" :aria-label="t('music.playlists.back')" @click="backToList">
        <el-icon :size="16"><ArrowLeft /></el-icon>
        <span>{{ t('music.playlists.back') }}</span>
      </button>

      <div v-if="detailLoading" class="state-card" aria-busy="true">
        <p class="text-sm text-c-muted">{{ t('music.common.loadingPlaylist') }}</p>
      </div>

      <template v-else>
        <div class="detail-hero music-glass">
          <div class="detail-cover music-cover">
            <img
              v-if="detail.playlist.cover_url"
              :src="musicCoverThumb(detail.playlist.cover_url, 240)"
              decoding="async"
              :alt="t('music.common.playlistCoverAlt', { name: detail.playlist.name })"
            />
            <el-icon v-else :size="44" class="text-c-muted"><Headset /></el-icon>
          </div>
          <div class="min-w-0 detail-meta">
            <p class="detail-kind">
              {{ detail.playlist.ownership === 'collected' ? t('music.playlists.collectedFull') : t('music.playlists.createdFull') }}
            </p>
            <h2 class="detail-title">{{ detail.playlist.name }}</h2>
            <p class="detail-count">{{ t('music.common.totalTracks', { count: detail.tracks.length }) }}</p>
            <div class="detail-actions">
              <button class="music-primary-btn" type="button" :disabled="!detail.tracks.length || playAllLoading" @click="playAllTracks">
                <el-icon :size="15"><VideoPlay /></el-icon>
                <span>{{ playAllLoading ? t('music.common.playingAll') : t('music.common.playAll') }}</span>
              </button>
              <span class="hint">{{ t('music.common.localQueueHint') }}</span>
            </div>
          </div>
        </div>

        <div v-if="detailError" class="notice-card" role="alert" aria-live="polite">
          <el-icon :size="19" class="text-c-warning"><WarningFilled /></el-icon>
          <span>{{ detailError }}</span>
          <div class="notice-actions">
            <el-button size="small" :icon="Refresh" @click="openPlaylist(detail.playlist)">{{ t('common.retry') }}</el-button>
            <el-button v-if="needLogin" size="small" type="primary" @click="openLogin">{{ detail.reason === MUSIC_REASON.CREDENTIAL_INVALID ? t('music.common.rescan') : t('music.login.scanLogin') }}</el-button>
          </div>
        </div>

        <div v-if="detail.tracks.length" class="music-track-list detail-tracks" aria-live="polite">
          <div
            v-for="(track, index) in detail.tracks"
            :key="`${track.id}-${index}`"
            class="music-track-row"
            :class="{ 'is-current': isCurrent(track.id) }"
            role="button"
            tabindex="0"
            :aria-label="
              isCurrent(track.id)
                ? t('music.common.nowPlayingTrackAria', { title: track.title, artist: track.artist })
                : t('music.common.playTrackAria', { title: track.title, artist: track.artist })
            "
            @click="player.play(track)"
            @keydown.enter="player.play(track)"
            @keydown.space.prevent="player.play(track)"
          >
            <span class="music-track-index">{{ String(index + 1).padStart(2, '0') }}</span>
            <div class="track-cover music-cover">
              <img v-if="track.cover_url" :src="musicCoverThumb(track.cover_url, 80)" decoding="async" :alt="t('music.common.albumCoverAlt', { title: track.title })" loading="lazy" />
              <el-icon v-else :size="18" class="text-c-muted"><Headset /></el-icon>
            </div>
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-semibold text-c-strong">{{ track.title }}</p>
              <p class="truncate text-xs text-c-muted">{{ track.artist }} · {{ track.album || t('music.common.unknownAlbum') }}</p>
            </div>
            <span v-if="isCurrent(track.id)" class="now-playing">
              <el-icon :size="14"><VideoPlay /></el-icon>
              <span>{{ t('music.common.nowPlaying') }}</span>
            </span>
            <MusicLikeButton :track="track" compact />
            <span class="music-duration">{{ formatDuration(track.duration_ms) }}</span>
          </div>
        </div>
        <div v-else-if="!detailError" class="state-card">
          <el-icon :size="28" class="text-c-muted"><Box /></el-icon>
          <p class="mt-3 text-sm text-c-strong">{{ t('music.common.emptyPlaylist') }}</p>
        </div>
      </template>
    </section>

    <!-- 列表视图 -->
    <section v-else aria-live="polite">
      <div v-if="playNotice" class="notice-card list-notice" role="alert" aria-live="polite">
        <el-icon :size="19" class="text-c-warning"><WarningFilled /></el-icon>
        <span>{{ playNotice }}</span>
        <div v-if="needsMusicLogin(playNoticeReason)" class="notice-actions">
          <el-button size="small" type="primary" @click="openLogin">
            {{ playNoticeReason === MUSIC_REASON.CREDENTIAL_INVALID ? t('music.common.rescan') : t('music.login.scanLogin') }}
          </el-button>
        </div>
      </div>

      <div v-if="loading" class="playlist-grid" aria-busy="true">
        <div v-for="i in 8" :key="i" class="skeleton-card">
          <div class="skeleton-cover" />
          <div class="skeleton-line w-3/4" />
          <div class="skeleton-line w-1/3" />
        </div>
      </div>

      <div v-else-if="showListError" class="state-card" role="alert">
        <el-icon :size="28" class="text-c-warning"><WarningFilled /></el-icon>
        <p class="mt-3 text-sm text-c-strong">{{ errorText }}</p>
        <div class="notice-actions centered">
          <el-button size="small" :icon="Refresh" @click="loadPlaylists">{{ t('common.retry') }}</el-button>
          <el-button v-if="needLogin" size="small" type="primary" @click="openLogin">{{ listResult.reason === MUSIC_REASON.CREDENTIAL_INVALID ? t('music.common.rescan') : t('music.login.scanLogin') }}</el-button>
        </div>
      </div>

      <div v-else-if="listResult.playlists.length" class="playlist-grid">
        <div
          v-for="playlist in listResult.playlists"
          :key="playlist.id"
          class="playlist-card music-card"
          role="button"
          tabindex="0"
          :aria-label="t('music.playlists.openAria', { name: playlist.name, count: playlist.track_count })"
          @click="openPlaylist(playlist)"
          @keydown.enter.self="openPlaylist(playlist)"
          @keydown.space.self.prevent="openPlaylist(playlist)"
        >
          <div class="card-cover music-cover">
            <img v-if="playlist.cover_url" :src="musicCoverThumb(playlist.cover_url, 240)" decoding="async" :alt="t('music.common.playlistCoverAlt', { name: playlist.name })" loading="lazy" />
            <el-icon v-else :size="32" class="text-c-muted"><Headset /></el-icon>
            <button
              class="card-play"
              :class="{ 'is-loading': playingPlaylistId === playlist.id, 'is-busy': playAllLoading }"
              type="button"
              :aria-disabled="playAllLoading ? 'true' : undefined"
              :aria-busy="playingPlaylistId === playlist.id"
              :aria-label="t('music.playlists.playAria', { name: playlist.name })"
              :title="t('music.playlists.playAria', { name: playlist.name })"
              @click.stop="playPlaylistDirect(playlist)"
            >
              <el-icon :size="18"><VideoPlay /></el-icon>
            </button>
          </div>
          <p class="card-name">{{ playlist.name }}</p>
          <p class="card-meta">
            {{
              t('music.playlists.cardMeta', {
                count: playlist.track_count,
                kind: playlist.ownership === 'collected' ? t('music.playlists.collected') : t('music.playlists.created'),
              })
            }}
          </p>
        </div>
      </div>

      <div v-else class="state-card">
        <el-icon :size="28" class="text-c-muted"><Box /></el-icon>
        <p class="mt-3 text-sm text-c-strong">{{ t('music.playlists.emptyTitle') }}</p>
        <p class="mt-1 text-xs text-c-muted">{{ t('music.playlists.emptyDesc') }}</p>
      </div>
    </section>
  </div>
</template>

<style scoped>
.music-playlists {
  padding: 24px 30px 40px;
}
.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 28px;
}
.page-title {
  color: var(--c-strong);
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.02em;
  line-height: 1.2;
}
.page-sub {
  max-width: 620px;
  margin-top: 7px;
  color: var(--c-muted);
  font-size: 12px;
  line-height: 1.6;
}
.playlist-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 22px 18px;
}
.playlist-card {
  width: 100%;
  min-width: 0;
}
.card-cover {
  aspect-ratio: 1;
}
.card-play {
  position: absolute;
  right: 10px;
  bottom: 10px;
  z-index: 1;
  display: flex;
  width: 40px;
  height: 40px;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: 0;
  border-radius: var(--music-radius-control);
  background: var(--c-strong);
  color: var(--c-bg);
  box-shadow: var(--c-shadow-panel);
  cursor: pointer;
  opacity: 0;
  transform: translateY(4px);
  transition: opacity 180ms var(--music-ease), transform 180ms var(--music-ease);
}
.playlist-card:hover .card-play,
.playlist-card:focus-visible .card-play,
.playlist-card:focus-within .card-play,
.card-play:focus-visible,
.card-play.is-loading {
  opacity: 1;
  transform: translateY(0);
}
.card-play:hover {
  transform: translateY(0) scale(1.06);
}
.card-play:focus-visible {
  outline: 2px solid var(--music-accent);
  outline-offset: 2px;
}
.card-play.is-busy {
  cursor: wait;
}
.card-play.is-loading {
  opacity: 0.8;
}
@media (hover: none) {
  .card-play {
    opacity: 1;
    transform: translateY(0);
  }
}
.card-name {
  overflow: hidden;
  margin-top: 11px;
  color: var(--c-strong);
  font-size: 13px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.card-meta {
  overflow: hidden;
  margin-top: 3px;
  color: var(--c-muted);
  font-size: 11.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.back-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 16px;
  padding: 6px 11px;
  border: 1px solid var(--c-border-soft);
  border-radius: var(--music-radius-control);
  background: var(--c-surface-2);
  color: var(--c-secondary);
  font-size: 12px;
  cursor: pointer;
}
.detail-hero {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 24px;
  padding: 26px;
  border-radius: var(--music-radius-panel);
  overflow: hidden;
}
.detail-hero::before {
  position: absolute;
  inset: 0;
  background: radial-gradient(420px 220px at 0% 0%, var(--music-accent-wash), transparent 70%);
  content: '';
  pointer-events: none;
}
.detail-cover {
  position: relative;
  width: 178px;
  height: 178px;
  flex-shrink: 0;
}
.detail-meta {
  position: relative;
  padding-top: 12px;
}
.detail-kind {
  color: var(--c-muted);
  font-size: 11px;
}
.detail-title {
  margin-top: 6px;
  color: var(--c-strong);
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.02em;
  line-height: 1.25;
}
.detail-count {
  margin-top: 8px;
  color: var(--c-muted);
  font-size: 12px;
}
.detail-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 14px;
  margin-top: 18px;
}
.hint {
  color: var(--c-muted);
  font-size: 11px;
}
.detail-tracks {
  margin-top: 18px;
}
.track-cover {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 8px;
}
.now-playing {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--music-accent);
  font-size: 11px;
  white-space: nowrap;
}
.notice-card {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-top: 16px;
  padding: 12px 14px;
  border: 1px solid var(--c-border);
  border-radius: 12px;
  background: var(--c-surface-2);
  color: var(--c-text);
  font-size: 13px;
}
.notice-actions {
  display: flex;
  gap: 8px;
}
.notice-actions.centered {
  margin-top: 16px;
}
.list-notice {
  margin-top: 0;
  margin-bottom: 16px;
}
.state-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 260px;
  border: 1px dashed var(--c-border);
  border-radius: var(--music-radius-card);
  background: var(--c-surface-2);
  text-align: center;
}
.skeleton-card {
  padding: 12px 12px 15px;
  border: 1px solid var(--music-glass-border);
  border-radius: var(--music-radius-card);
  background: var(--music-glass);
}
.skeleton-cover {
  aspect-ratio: 1;
  border-radius: var(--music-radius-cover);
}
.skeleton-line,
.skeleton-cover {
  background: linear-gradient(90deg, var(--c-surface-3), var(--c-fill), var(--c-surface-3));
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite;
}
.skeleton-line {
  height: 10px;
  margin-top: 11px;
  border-radius: 5px;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
@media (max-width: 720px) {
  .page-head { flex-direction: column; }
  .detail-hero { flex-direction: column; }
  .detail-cover { width: 124px; height: 124px; }
  .page-title { font-size: 25px; }
}
@media (prefers-reduced-motion: reduce) {
  .playlist-card,
  .card-play { transition: none; }
  .skeleton-line,
  .skeleton-cover { animation: none; }
}
</style>
