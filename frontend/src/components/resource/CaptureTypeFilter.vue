<template>
  <NPopover trigger="click" placement="bottom" :show="show" style="padding: 0" @update:show="toggle">
    <template #trigger>
      <div
        class="bg-app-background text-app-accent relative flex h-[34px] min-w-[100px] items-center gap-2 rounded-md border px-2.5 text-sm transition-colors hover:border-app-accent [--wails-draggable:no-drag]"
        :class="show ? 'border-app-accent' : 'border-app-border'"
        @keydown.esc="show = false"
      >
        <button
          type="button"
          class="absolute inset-0 cursor-pointer rounded-md focus-visible:outline-app-accent"
          :aria-label="`${t('index.grab_type')} · ${summary}`"
          :aria-expanded="show"
          :title="summary"
        />
        <span v-if="!selected.length">{{ t("index.all") }}</span>
        <span v-for="option in selected.slice(0, 3)" :key="option.value" class="inline-flex items-center gap-1">
          <span class="max-w-24 truncate">{{ option.label }}</span>
          <button
            type="button"
            class="relative inline-flex rounded p-0.5 hover:bg-app-surface-hover"
            :aria-label="`${t('common.delete')} ${option.label}`"
            @click.stop="apply(value.filter((item) => item !== option.value))"
          >
            <NIcon :component="CloseOutline" />
          </button>
        </span>
        <span v-if="selected.length > 3">+{{ selected.length - 3 }}</span>
        <NIcon :component="ChevronDown" class="text-app-muted pointer-events-none ml-auto transition-transform" :class="{'rotate-180': show}" />
      </div>
    </template>
    <div class="max-w-[min(20rem,80vw)]" @keydown.esc="show = false">
      <NScrollbar style="max-height: 240px">
        <NCheckboxGroup v-model:value="draft" :options="options" :aria-label="t('index.grab_type')" class="flex flex-col gap-3 p-3 [&_.n-checkbox]:!mr-0" />
      </NScrollbar>
      <div class="border-app-border flex justify-evenly gap-2 border-t px-3 py-2">
        <NButton size="tiny" @click="apply([])">{{ labels.clear }}</NButton>
        <NButton size="tiny" type="primary" @click="apply(draft)">{{ labels.confirm }}</NButton>
      </div>
    </div>
  </NPopover>
</template>

<script setup lang="ts">
import {computed, onDeactivated, ref} from "vue"
import {useI18n} from "vue-i18n"
import {enUS, NButton, NCheckboxGroup, NIcon, NPopover, NScrollbar, zhCN} from "naive-ui"
import {ChevronDown, CloseOutline} from "@vicons/ionicons5"

const props = defineProps<{options: {value: string; label: string}[]}>()
const value = defineModel<string[]>("value", {required: true})
const {t, locale} = useI18n()
const labels = computed(() => (locale.value === "zh" ? zhCN : enUS).DataTable)
const show = ref(false)
const draft = ref<string[]>([])
const selected = computed(() => props.options.filter((option) => value.value.includes(option.value)))
const summary = computed(() => selected.value.map((option) => option.label).join(", ") || t("index.all"))

function toggle(open: boolean) {
  if (open) draft.value = selected.value.map((option) => option.value)
  show.value = open
}

function apply(values: string[]) {
  const available = values.filter((item) => props.options.some((option) => option.value === item))
  value.value = available.length ? available : ["all"]
  show.value = false
}

onDeactivated(() => (show.value = false))
</script>
