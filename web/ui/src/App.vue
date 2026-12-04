<script setup lang="ts">
import AuthCard from '@oxeu/center-common/ui/AuthCard.vue'
import ToastViewport from '@oxeu/center-common/ui/ToastViewport.vue'
import { computed, defineAsyncComponent, onMounted, watch } from 'vue'
import type { PageData } from './data.ts'
import PageHeader from './PageHeader.vue'
import { createPage } from './page.ts'
import { useTheme } from './theme.ts'
import { mountToasts, notify, setToastTheme } from './toast.ts'

const WorkspacePage = defineAsyncComponent(() => import('./WorkspacePage.vue'))
const OAuthConsentPage = defineAsyncComponent(() => import('./OAuthConsentPage.vue'))

const { data } = defineProps<{ data: PageData }>()
const { theme, toggleTheme } = useTheme()
watch(theme, (value) => setToastTheme(value))
const isDocs = computed(() => data.page === 'docs')
const mode = computed(() => {
  if (isDocs.value) return 'docs'
  return data.page === 'login' || data.page === 'oauth-consent' ? 'auth' : 'workspace'
})
const page = createPage(data)
const { msg } = page
const title = computed(() => data.project?.name ?? msg(data.title))
const oauthHref = computed(() => (data.oauthEnabled ? '/auth/login' : ''))
const oauthLabel = computed(() => msg('login.continue', { ProviderName: data.providerName }))
const loginSubtitle = computed(() => msg('login.subtitle', { ProviderName: data.providerName }))
onMounted(() => {
  mountToasts(data.lang, data.nonce, theme.value)
  if (data.flash) notify(data.flash.level, data.flash.message)
  if (data.page === 'login' && !data.oauthEnabled) notify('info', msg('login.notConfigured'))
})
</script>
<template>
  <div :data-theme="theme" class="app-frame">
    <PageHeader :data="data" :msg="msg" :theme="theme" :mode="mode" @toggle-theme="toggleTheme">
      <WorkspacePage v-if="mode === 'workspace'" :data="data" :page="page" :title="title" />
      <div v-else-if="mode === 'auth'" id="main" tabindex="-1" class="auth-main">
        <AuthCard
          v-if="data.page === 'login'"
          :title="msg('login.title')"
          :eyebrow="msg('app.name')"
          logo-src="/static/brand/icon-32.webp"
          logo-srcset="/static/brand/icon-64.webp 2x, /static/brand/icon-128.webp 4x"
          :subtitle="loginSubtitle"
          :oauth-href="oauthHref"
          :oauth-label="oauthLabel"
        />
        <OAuthConsentPage v-else :data="data" :page="page" />
      </div>
    </PageHeader>
    <ToastViewport />
  </div>
</template>

<style lang="less" scoped>
.app-frame {
  background: var(--color-background);
  color: var(--color-foreground);
}

.auth-main {
  width: 100%;
}
</style>
