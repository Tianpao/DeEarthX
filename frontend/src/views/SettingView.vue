<script lang="ts" setup>
import { computed, onMounted } from 'vue';
import type { Component } from 'vue';
import {
  ApiOutlined,
  CloudDownloadOutlined,
  GlobalOutlined,
  SettingOutlined
} from '@antdv-next/icons';
import { useI18n } from 'vue-i18n';
import { setLanguage, type Language } from '../utils/i18n';
import { useSettingStore } from '../stores';

interface SettingItem {
  key: string;
  name: string;
  description: string;
  path: string;
  defaultValue: boolean;
}

interface SettingSelectItem {
  key: string;
  name: string;
  description: string;
  path: string;
  options: { label: string; value: string }[];
}

interface SettingCategory {
  id: string;
  title: string;
  icon: Component;
  items: SettingItem[];
  selectItems?: SettingSelectItem[];
  hasLanguage?: boolean;
}

const { t, locale } = useI18n();
const settingStore = useSettingStore();

const settings = computed<SettingCategory[]>(() => {
  return [
    {
      id: 'filter',
      title: t('setting.category_filter'),
      icon: ApiOutlined,
      items: [
        {
          key: 'hashes',
          name: t('setting.filter_hashes_name'),
          description: t('setting.filter_hashes_desc'),
          path: 'filter.hashes',
          defaultValue: false
        },
        {
          key: 'dexpub',
          name: t('setting.filter_dexpub_name'),
          description: t('setting.filter_dexpub_desc'),
          path: 'filter.dexpub',
          defaultValue: false
        },
        {
          key: 'modrinth',
          name: t('setting.filter_modrinth_name'),
          description: t('setting.filter_modrinth_desc'),
          path: 'filter.modrinth',
          defaultValue: false
        },
        {
          key: 'mcmod',
          name: t('setting.filter_mcmod_name'),
          description: t('setting.filter_mcmod_desc'),
          path: 'filter.mcmod',
          defaultValue: false
        },
        {
          key: 'curseforge',
          name: t('setting.filter_curseforge_name'),
          description: t('setting.filter_curseforge_desc'),
          path: 'filter.curseforge',
          defaultValue: false
        },
        {
          key: 'mixins',
          name: t('setting.filter_mixins_name'),
          description: t('setting.filter_mixins_desc'),
          path: 'filter.mixins',
          defaultValue: false
        }
      ]
    },
    {
      id: 'mirror',
      title: t('setting.category_mirror'),
      icon: CloudDownloadOutlined,
      selectItems: [
        {
          key: 'mcimirror',
          name: t('setting.mirror_mcimirror_name'),
          description: t('setting.mirror_mcimirror_desc'),
          path: 'mirror.mcimirror',
          options: [
            { label: t('setting.mirror_mcim_on'), value: 'on' },
            { label: t('setting.mirror_mcim_partial'), value: 'partial' },
            { label: t('setting.mirror_mcim_off'), value: 'off' }
          ]
        }
      ],
      items: [
        {
          key: 'bmclapi',
          name: t('setting.mirror_bmclapi_name'),
          description: t('setting.mirror_bmclapi_desc'),
          path: 'mirror.bmclapi',
          defaultValue: false
        }
      ]
    },
    {
      id: 'system',
      title: t('setting.category_system'),
      icon: SettingOutlined,
      hasLanguage: true,
      items: [
        {
          key: 'oaf',
          name: t('setting.system_oaf_name'),
          description: t('setting.system_oaf_desc'),
          path: 'oaf',
          defaultValue: false
        },
        {
          key: 'showSponsorAd',
          name: t('setting.system_sponsor_ad_name'),
          description: t('setting.system_sponsor_ad_desc'),
          path: 'showSponsorAd',
          defaultValue: true
        }
      ]
    }
  ];
});

const languageOptions = computed(() => {
  return [
    { label: '简体中文', value: 'zh_cn' },
    { label: '繁體中文（香港）', value: 'zh_hk' },
    { label: '繁體中文（台灣）', value: 'zh_tw' },
    { label: 'English', value: 'en_us' }
  ];
});

function handleLanguageChange(value: Language) {
  setLanguage(value);
}

function getConfigValue(path: string): boolean {
  const value = settingStore.getConfigValue(path);
  if (typeof value === 'boolean') {
    return value;
  }
  console.warn(`Config value at path "${path}" is not a boolean:`, value);
  return false;
}

function setConfigValue(path: string, newValue: boolean): void {
  settingStore.setConfigValue(path, newValue);
}

function getSelectConfigValue(path: string): string {
  const value = settingStore.getConfigValue(path);
  if (typeof value === 'string') {
    return value;
  }
  console.warn(`Config value at path "${path}" is not a string:`, value);
  return 'on';
}

function setSelectConfigValue(path: string, newValue: string): void {
  settingStore.setConfigValue(path, newValue);
}

defineExpose({
  refreshConfig: () => settingStore.refreshConfig()
});

onMounted(() => {
  settingStore.initialize();
});
</script>

<template>
  <div class="ui-page">
    <div class="ui-container">
      <header class="ui-page-header">
        <h1>{{ t('menu.setting') }}</h1>
      </header>

      <section
        v-for="category in settings"
        :key="category.id"
        class="ui-panel settings-panel"
      >
        <div class="category-header tw:flex tw:items-center tw:gap-2.5">
          <div class="setting-icon">
            <component :is="category.icon" />
          </div>
          <h2>{{ category.title }}</h2>
        </div>

        <div class="setting-list">
          <article
            v-if="category.hasLanguage"
            class="setting-row setting-row-select"
          >
            <div class="tw:flex tw:min-w-0 tw:flex-1 tw:items-center tw:gap-2.5">
              <div class="setting-icon">
                <GlobalOutlined />
              </div>
              <div class="tw:min-w-0 tw:flex-1">
                <h3>{{ t('setting.language_title') }}</h3>
                <p>{{ t('setting.language_desc') }}</p>
              </div>
            </div>
            <a-select
              :value="locale"
              :aria-label="t('setting.language_title')"
              :options="languageOptions"
              @change="handleLanguageChange"
              class="setting-select"
            />
          </article>

          <article
            v-for="item in category.items"
            :key="item.key"
            class="setting-row"
          >
            <div class="tw:flex tw:min-w-0 tw:flex-1 tw:items-center tw:gap-2.5">
              <div class="setting-icon">
                <component :is="category.icon" />
              </div>
              <div class="tw:min-w-0 tw:flex-1">
                <h3>{{ item.name }}</h3>
                <p>{{ item.description }}</p>
              </div>
            </div>
            <a-switch
              class="tw:shrink-0"
              :checked="getConfigValue(item.path)"
              :aria-label="item.name"
              @change="setConfigValue(item.path, $event)"
            />
          </article>

          <article
            v-for="item in category.selectItems"
            :key="item.key"
            class="setting-row setting-row-select"
          >
            <div class="tw:flex tw:min-w-0 tw:flex-1 tw:items-center tw:gap-2.5">
              <div class="setting-icon">
                <component :is="category.icon" />
              </div>
              <div class="tw:min-w-0 tw:flex-1">
                <h3>{{ item.name }}</h3>
                <p>{{ item.description }}</p>
              </div>
            </div>
            <a-segmented
              :value="getSelectConfigValue(item.path)"
              :aria-label="item.name"
              :options="item.options"
              @change="setSelectConfigValue(item.path, $event)"
              class="tw:shrink-0"
            />
          </article>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.category-header { margin-bottom: 16px; }
.category-header h2 { margin: 0; font-size: 17px; font-weight: 600; }
.setting-list { display: flex; flex-direction: column; }
.setting-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 18px 0;
  min-width: 0;
}
.setting-row + .setting-row { border-top: 1px solid var(--ant-color-border-secondary); }
.setting-row:last-child { padding-bottom: 0; }
.setting-row h3 { margin: 0; font-size: 14px; font-weight: 500; line-height: 1.6; overflow-wrap: anywhere; }
.setting-row p { margin: 4px 0 0; font-size: 13px; line-height: 1.65; color: var(--ant-color-text-secondary); overflow-wrap: anywhere; }
.setting-icon { display: grid; place-items: center; width: 28px; flex-shrink: 0; color: var(--ui-icon-mint); font-size: 17px; }
.setting-select { width: 160px; flex-shrink: 0; }
@media (max-width: 600px) {
  .setting-row { gap: 16px; }
  .setting-row-select { flex-wrap: wrap; }
  .setting-row-select > :first-child { flex-basis: 100%; }
  .setting-row-select > :last-child { margin-left: 38px; max-width: calc(100% - 38px); }
}
</style>
