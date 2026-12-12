<script lang="ts" setup>
import { GithubOutlined } from '@antdv-next/icons';
import { ref, onMounted, computed } from "vue";
import { useI18n } from 'vue-i18n';
import {Browser} from '@wailsio/runtime'
import { SponsorAd } from '&/dex/backend/services/sponsorservice';

const { t } = useI18n();
const githubUrl = 'https://github.com/Tianpao/DeEarthX';

interface Sponsor {
    id: number | string;
    name: string;
    imageUrl: string;
    type: string;
    url: string;
    tone: 'gold' | 'silver' | 'bronze' | 'blue' | 'emerald' | 'violet';
}

interface VersionInfo {
    version: string;
    buildTime: string;
    author: string;
}

const sponsors = ref<Sponsor[]>([]);
const currentVersion = ref<string>(t('common.loading'));
const buildTime = ref<string>('');

const localSponsors: Sponsor[] = [
    {
        id: "elfidc",
        name: t('about.sponsor_elfidc'),
        imageUrl: "./elfidc.svg",
        type: t('about.sponsor_type_gold'),
        url: "https://www.elfidc.com",
        tone: 'gold'
    }
];

async function getVersionFromJson(): Promise<VersionInfo> {
    try {
        const response = await fetch('/version.json');
        if (!response.ok) {
            throw new Error(t('about.version_file_read_failed'));
        }
        return await response.json();
    } catch (error) {
        console.error('读取 version.json 失败:', error);
        return {
            version: '1.0.0',
            buildTime: 'Unknown',
            author: 'Tianpao'
        };
    }
}

async function getCurrentVersion() {
    const versionInfo = await getVersionFromJson();
    currentVersion.value = versionInfo.version;
    buildTime.value = versionInfo.buildTime;
}

async function fetchSponsors() {
    try {
        const response = {data:await SponsorAd()} as {data:Sponsor[]}
        console.log(response)
        if (response.data && Array.isArray(response.data) && response.data.length > 0) {
            sponsors.value = response.data.map(s => ({
                ...s,
                type: s.tone === 'gold' ? t('about.sponsor_type_gold') :
                      s.tone === 'silver' ? t('about.sponsor_type_silver') : t('about.sponsor_type_bronze')
            }));
        } else {
            sponsors.value = localSponsors;
        }
    } catch (error) {
        console.warn('获取云端赞助商列表失败，使用本地数据:', error);
        sponsors.value = localSponsors;
    }
}

async function open(url: string) {
    try {
        await Browser.OpenURL(url);
    } catch (error) {
        console.error('Failed to open URL:', error, url);
    }
}

const thanksList = computed(() => {
    return [
        {
            id: "user",
            name: t('about.author_tianpao'),
            avatar: "./tianpao.jpg",
            contribution: t('about.contribution_author'),
            bilibiliUrl: "https://space.bilibili.com/1728953419"
        },
        {
            id: "dev2",
            name: "XCC",
            avatar: "./xcc.jpg",
            contribution: t('about.contribution_dev2'),
            bilibiliUrl: "https://space.bilibili.com/3546586967706135"
        },
        {
            id: "mirror-bmclapi",
            name: "bangbang93",
            avatar: "./bb93.jpg",
            contribution: t('about.contribution_bangbang93')
        },
        {
            id: "mirror-mcim",
            name: "z0z0r4",
            avatar: "./z0z0r4.jpg",
            contribution: t('about.contribution_z0z0r4')
        }
    ];
});

const sponsorToneClasses: Record<Sponsor['tone'], string> = {
    gold: 'tw:bg-amber-50 tw:text-amber-700 tw:ring-1 tw:ring-amber-200',
    silver: 'tw:bg-slate-100 tw:text-slate-600 tw:ring-1 tw:ring-slate-200',
    bronze: 'tw:bg-orange-50 tw:text-orange-700 tw:ring-1 tw:ring-orange-200',
    blue: 'tw:bg-sky-50 tw:text-sky-700 tw:ring-1 tw:ring-sky-200',
    emerald: 'tw:bg-emerald-50 tw:text-emerald-700 tw:ring-1 tw:ring-emerald-200',
    violet: 'tw:bg-violet-50 tw:text-violet-700 tw:ring-1 tw:ring-violet-200'
};

function contant(sponsor: Sponsor) {
    void open(sponsor.url);
}

function openBilibili(url: string) {
    void open(url);
}

function openGithub() {
    void open(githubUrl);
}

onMounted(() => {
    fetchSponsors();
    getCurrentVersion();
});
</script>

<template>
    <div class="ui-page">
        <div class="ui-container">
            <header class="ui-page-header">
                <h1>{{ t('menu.about') }}</h1>
            </header>
            <section class="ui-panel about-overview">
                <div class="about-brand">
                    <img src="/icons/32x32.png" alt="" class="about-logo" />
                    <div>
                        <h2>{{ t('common.app_name') }}</h2>
                        <a-button type="link" class="github-link" @click="openGithub">
                            <template #icon><GithubOutlined /></template>
                            GitHub
                        </a-button>
                    </div>
                </div>
                <dl class="version-info">
                    <div>
                        <dt>{{ t('about.current_version') }}</dt>
                        <dd>{{ currentVersion }}</dd>
                    </div>
                    <div>
                        <dt>{{ t('about.build_time') }}</dt>
                        <dd>{{ buildTime }}</dd>
                    </div>
                </dl>
            </section>

            <section class="ui-panel">
                <div class="about-section-header">
                    <h2>{{ t('about.development_team') }}</h2>
                    <p>{{ t('about.development_team_desc') }}</p>
                </div>

                <div class="about-list">
                    <article
                        v-for="item in thanksList"
                        :key="item.id"
                        class="member-row"
                    >
                        <div class="tw:flex tw:min-w-0 tw:flex-1 tw:items-center tw:gap-3">
                            <img class="member-avatar" :src="item.avatar" :alt="item.name">
                            <div class="tw:min-w-0 tw:flex-1">
                                <div class="tw:flex tw:flex-wrap tw:items-center tw:gap-2">
                                    <h3 class="member-name">{{ item.name }}</h3>
                                    <span class="contribution-badge">
                                        {{ item.contribution }}
                                    </span>
                                </div>
                            </div>
                        </div>

                        <a-button
                            v-if="item.bilibiliUrl"
                            type="default"
                            class="member-link"
                            @click="openBilibili(item.bilibiliUrl)"
                        >
                            {{ t('about.bilibili_home') }}
                        </a-button>
                    </article>
                </div>
            </section>

            <section class="ui-panel">
                <div class="about-section-header">
                    <h2>{{ t('about.sponsor') }}</h2>
                    <p>{{ t('about.sponsor_desc') }}</p>
                </div>

                <div class="about-list">
                    <button
                        v-for="sponsor in sponsors"
                        :key="sponsor.id"
                        type="button"
                        class="sponsor-row"
                        @click="contant(sponsor)"
                    >
                        <div class="tw:flex tw:min-w-0 tw:items-center tw:gap-3">
                            <div class="sponsor-logo">
                                <img class="tw:max-h-8 tw:max-w-8 tw:object-contain" :src="sponsor.imageUrl" :alt="sponsor.name">
                            </div>
                            <div class="tw:min-w-0">
                                <div class="tw:flex tw:flex-wrap tw:items-center tw:gap-2">
                                    <h3 class="member-name">{{ sponsor.name }}</h3>
                                    <span
                                        class="tw:inline-flex tw:items-center tw:rounded-md tw:px-2.5 tw:py-1 tw:text-xs tw:font-medium"
                                        :class="sponsorToneClasses[sponsor.tone]"
                                    >
                                        {{ sponsor.type }}
                                    </span>
                                </div>
                            </div>
                        </div>
                        <span class="sponsor-link">{{ t('about.visit_website') }}</span>
                    </button>
                </div>
            </section>
        </div>
    </div>
</template>

<style scoped>
.about-overview { display: flex; align-items: center; justify-content: space-between; gap: 32px; }
.about-brand { display: flex; align-items: center; gap: 16px; min-width: 0; }
.about-logo { width: 44px; height: 44px; object-fit: contain; }
.about-brand h2 { margin: 0; font-size: 22px; font-weight: 600; overflow-wrap: anywhere; }
.github-link { height: auto; padding: 0; margin-top: 6px; font-size: 13px; }
.version-info { display: flex; flex-wrap: wrap; gap: 20px 40px; margin: 0; }
.version-info > div { min-width: 0; }
.version-info dt { font-size: 12px; color: var(--ant-color-text-secondary); }
.version-info dd { margin: 8px 0 0; font-size: 14px; font-weight: 500; overflow-wrap: anywhere; font-variant-numeric: tabular-nums; }
.about-section-header { margin-bottom: 8px; }
.about-section-header h2 { margin: 0; font-size: 17px; font-weight: 600; }
.about-section-header p { margin: 6px 0 0; font-size: 13px; line-height: 1.6; color: var(--ant-color-text-secondary); }
.about-list { display: flex; flex-direction: column; }
.member-row, .sponsor-row { display: flex; width: 100%; align-items: center; justify-content: space-between; gap: 16px; padding: 18px 0; }
.member-row + .member-row, .sponsor-row + .sponsor-row { border-top: 1px solid var(--ant-color-border-secondary); }
.member-row:last-child, .sponsor-row:last-child { padding-bottom: 0; }
.member-avatar { width: 40px; height: 40px; flex-shrink: 0; border-radius: 10px; object-fit: cover; border: 1px solid var(--ant-color-border-secondary); }
.member-name { margin: 0; font-size: 14px; font-weight: 500; overflow-wrap: anywhere; }
.contribution-badge { padding: 3px 8px; border-radius: 6px; background: var(--ant-color-primary-bg); color: var(--ant-color-primary-text); font-size: 12px; line-height: 1.6; }
.member-link { flex-shrink: 0; }
.sponsor-row { text-align: left; background: transparent; cursor: pointer; }
.sponsor-row > div { min-width: 0; }
.sponsor-logo { display: grid; place-items: center; width: 40px; height: 40px; flex-shrink: 0; }
.sponsor-link { flex-shrink: 0; color: var(--ant-color-text-secondary); font-size: 13px; }
.sponsor-row:hover .sponsor-link { color: var(--ant-color-primary-text); }
.sponsor-row:focus-visible { outline: 2px solid var(--ant-color-primary); outline-offset: 4px; border-radius: 4px; }
@media (max-width: 600px) {
    .about-overview { flex-direction: column; align-items: stretch; gap: 24px; }
    .version-info { padding-top: 20px; border-top: 1px solid var(--ant-color-border-secondary); }
    .member-row, .sponsor-row { flex-wrap: wrap; }
    .member-row > div, .sponsor-row > div { flex-basis: 100%; }
    .member-link, .sponsor-link { margin-left: 52px; }
}
</style>
