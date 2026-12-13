<template>
  <b-modal
    id="settings-modal"
    title="Settings"
    size="lg"
    scrollable
    @show="onModalShow"
    hide-footer
  >
    <div class="d-flex justify-content-between align-items-center mb-3 flex-wrap">
      <b-button-group size="sm" class="mb-2 mb-sm-0">
        <b-button
          :variant="activeTab === 'appearance' ? 'dark' : 'outline-secondary'"
          @click="activeTab = 'appearance'"
        >
          🎨 Appearance
        </b-button>
        <b-button
          :variant="activeTab === 'apikeys' ? 'dark' : 'outline-secondary'"
          @click="activeTab = 'apikeys'"
        >
          🔑 API Keys
        </b-button>
      </b-button-group>

      <div>
        <b-button
          v-if="activeTab === 'apikeys'"
          size="sm"
          variant="dark"
          class="mr-2"
          :disabled="saving || loading"
          @click="saveSettings"
        >
          <b-spinner v-if="saving" small class="mr-1"></b-spinner>
          {{ saving ? "Saving…" : "Save Keys" }}
        </b-button>
        <b-button
          size="sm"
          variant="outline-secondary"
          @click="$bvModal.hide('settings-modal')"
        >
          Done
        </b-button>
      </div>
    </div>

    <!-- ==================== APPEARANCE TAB ==================== -->
    <div v-if="activeTab === 'appearance'" class="pb-4">
      <div class="mb-4">
        <label class="font-weight-bold d-block mb-2">Theme Mode</label>
        <b-row>
          <b-col
            v-for="preset in themePresets"
            :key="preset.id"
            cols="6"
            class="mb-2"
          >
            <button
              type="button"
              class="btn btn-block text-left p-2"
              :style="themeCardStyle(preset)"
              @click="selectTheme(preset.id)"
            >
              <div class="d-flex justify-content-between align-items-center">
                <span class="small font-weight-bold">{{ preset.label }}</span>
                <span v-if="appearance.theme === preset.id" class="small"
                  >✓</span
                >
              </div>
              <div class="mt-1 d-flex">
                <span
                  v-for="(dot, idx) in preset.dots"
                  :key="idx"
                  :style="{
                    width: '10px',
                    height: '10px',
                    borderRadius: '50%',
                    backgroundColor: dot,
                    display: 'inline-block',
                    marginRight: '4px',
                    border: '1px solid rgba(255,255,255,0.25)',
                  }"
                ></span>
              </div>
            </button>
          </b-col>
        </b-row>
      </div>

      <div class="mb-4">
        <label class="font-weight-bold d-block mb-2">Accent Color</label>
        <div class="d-flex align-items-center flex-wrap mb-2">
          <input
            type="color"
            v-model="appearance.accentColor"
            @input="onAppearanceChange"
            aria-label="Pick accent color"
            style="
              width: 44px;
              height: 36px;
              padding: 2px;
              border-radius: 6px;
              cursor: pointer;
              border: 1px solid var(--app-border);
              background: transparent;
            "
            class="mr-2"
          />
          <b-form-input
            v-model="appearance.accentColor"
            @change="onAppearanceChange"
            size="sm"
            style="max-width: 120px"
            placeholder="#38bdf8"
            class="mr-2"
          ></b-form-input>
          <small class="text-muted">Tap box to open color picker</small>
        </div>
        <div class="d-flex flex-wrap align-items-center">
          <button
            v-for="swatch in accentSwatches"
            :key="swatch.hex"
            type="button"
            class="color-swatch"
            :class="{
              active:
                appearance.accentColor.toLowerCase() ===
                swatch.hex.toLowerCase(),
            }"
            :style="{ backgroundColor: swatch.hex }"
            :title="swatch.name"
            @click="selectAccent(swatch.hex)"
          ></button>
        </div>
      </div>

      <div class="mb-4">
        <label for="font-family-select" class="font-weight-bold d-block mb-2">
          Font Family
        </label>
        <b-form-select
          id="font-family-select"
          v-model="appearance.fontFamily"
          :options="fontSelectOptions"
          size="sm"
          @change="onAppearanceChange"
        ></b-form-select>
      </div>

      <div class="mb-4">
        <div class="d-flex justify-content-between align-items-center mb-1">
          <label for="font-weight-range" class="font-weight-bold mb-0">
            Text Boldness
          </label>
          <b-badge variant="info">
            {{ currentWeightLabel }} ({{ appearance.fontWeight }})
          </b-badge>
        </div>
        <b-form-input
          id="font-weight-range"
          v-model.number="appearance.fontWeight"
          type="range"
          min="300"
          max="800"
          step="100"
          @input="onAppearanceChange"
        ></b-form-input>
        <div class="d-flex justify-content-between small text-muted">
          <span>Light</span>
          <span>Normal</span>
          <span>Medium</span>
          <span>Semi</span>
          <span>Bold</span>
          <span>Extra</span>
        </div>
      </div>

      <b-card class="mb-3" header="Live Preview">
        <p class="mb-1">
          <strong>+44 7400 123456</strong> — United Kingdom (Mobile)
        </p>
        <p class="small text-muted mb-2">
          Carrier, timezone, and worldwide OSINT scan output preview.
        </p>
        <div>
          <b-button size="sm" variant="dark" class="mr-2">Lookup</b-button>
          <b-button size="sm" variant="outline-primary" class="osint-link-btn mr-1"
            >Truecaller ↗</b-button
          >
          <b-button size="sm" variant="outline-primary" class="osint-link-btn mr-1"
            >Tellows ↗</b-button
          >
        </div>
      </b-card>

      <div class="d-flex justify-content-between align-items-center pt-2">
        <b-button size="sm" variant="outline-danger" @click="resetAppearance">
          Reset Defaults
        </b-button>
        <b-button
          size="sm"
          variant="dark"
          @click="$bvModal.hide('settings-modal')"
        >
          Apply & Close
        </b-button>
      </div>
    </div>

    <!-- ==================== API KEYS TAB ==================== -->
    <div v-if="activeTab === 'apikeys'" class="pb-4">
      <p class="text-muted small mb-3">
        Configure API keys for worldwide phone lookup providers. Offline
        <strong>Global Metadata</strong>, <strong>OSINT Directories</strong>,
        <strong>Google Search</strong>, and <strong>OVH</strong> work without
        any API key.
      </p>

      <div v-if="loading" class="text-center py-4">
        <b-spinner small class="mr-2"></b-spinner> Loading API keys…
      </div>

      <b-alert
        v-if="error"
        show
        variant="danger"
        dismissible
        @dismissed="error = ''"
      >
        {{ error }}
      </b-alert>

      <b-alert
        v-if="savedMessage"
        show
        variant="success"
        dismissible
        @dismissed="savedMessage = ''"
      >
        {{ savedMessage }}
      </b-alert>

      <div v-if="!loading">
        <b-form-group
          v-for="item in settings"
          :key="item.key"
          class="mb-3 pb-2 border-bottom"
        >
          <div
            class="d-flex justify-content-between align-items-center mb-1 flex-wrap"
          >
            <label :for="'setting-' + item.key" class="font-weight-bold mb-0">
              {{ item.label }}
            </label>
            <div>
              <b-badge
                :variant="formValues[item.key] ? 'success' : 'secondary'"
                class="mr-2"
              >
                {{ formValues[item.key] ? "Configured" : "Not set" }}
              </b-badge>
              <a
                v-if="item.docsUrl"
                :href="item.docsUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="small"
              >
                Get key ↗
              </a>
            </div>
          </div>

          <small class="form-text text-muted mt-0 mb-2">
            {{ item.description }}
          </small>

          <b-input-group size="sm">
            <b-form-input
              :id="'setting-' + item.key"
              v-model="formValues[item.key]"
              :type="item.secret && !revealed[item.key] ? 'password' : 'text'"
              :placeholder="item.placeholder"
              autocomplete="off"
              autocapitalize="off"
              spellcheck="false"
            ></b-form-input>
            <b-input-group-append>
              <b-button
                v-if="item.secret"
                variant="outline-secondary"
                @click="toggleReveal(item.key)"
              >
                {{ revealed[item.key] ? "Hide" : "Show" }}
              </b-button>
              <b-button
                v-if="formValues[item.key]"
                variant="outline-danger"
                @click="clearField(item.key)"
              >
                Clear
              </b-button>
            </b-input-group-append>
          </b-input-group>
        </b-form-group>

        <div class="d-flex justify-content-between align-items-center pt-2">
          <b-button
            size="sm"
            variant="outline-secondary"
            @click="$bvModal.hide('settings-modal')"
          >
            Close
          </b-button>
          <b-button
            size="sm"
            variant="dark"
            :disabled="saving || loading"
            @click="saveSettings"
          >
            <b-spinner v-if="saving" small class="mr-1"></b-spinner>
            {{ saving ? "Saving…" : "Save API Keys" }}
          </b-button>
        </div>
      </div>
    </div>
  </b-modal>
</template>

<script lang="ts">
import Vue from "vue";
import axios from "axios";
import config from "@/config";
import {
  ACCENT_SWATCHES,
  AppearanceSettings,
  DEFAULT_APPEARANCE,
  FONT_OPTIONS,
  ThemeMode,
  WEIGHT_OPTIONS,
  loadAppearance,
  saveAppearance,
} from "@/utils/appearance";

interface SettingItem {
  key: string;
  label: string;
  scanner: string;
  description: string;
  placeholder: string;
  docsUrl?: string;
  secret: boolean;
  value: string;
  configured: boolean;
}

interface ThemePreset {
  id: ThemeMode;
  label: string;
  bg: string;
  text: string;
  border: string;
  dots: string[];
}

export default Vue.extend({
  name: "SettingsModal",
  data() {
    return {
      activeTab: "appearance" as "appearance" | "apikeys",
      loading: false,
      saving: false,
      error: "",
      savedMessage: "",
      settings: [] as SettingItem[],
      formValues: {} as Record<string, string>,
      revealed: {} as Record<string, boolean>,
      appearance: loadAppearance() as AppearanceSettings,
      accentSwatches: ACCENT_SWATCHES,
      themePresets: [
        {
          id: "light",
          label: "Light",
          bg: "#f8fafc",
          text: "#0f172a",
          border: "#cbd5e1",
          dots: ["#ffffff", "#1e293b", "#38bdf8"],
        },
        {
          id: "dark",
          label: "Dark Mode",
          bg: "#0f172a",
          text: "#f1f5f9",
          border: "#334155",
          dots: ["#0f172a", "#1e293b", "#38bdf8"],
        },
        {
          id: "oled",
          label: "OLED Black",
          bg: "#000000",
          text: "#ffffff",
          border: "#333333",
          dots: ["#000000", "#111111", "#38bdf8"],
        },
        {
          id: "terminal",
          label: "Terminal Multi-Color",
          bg: "#030804",
          text: "#39ff14",
          border: "#39ff14",
          dots: ["#39ff14", "#00f5d4", "#ffb703", "#ff4ecd"],
        },
      ] as ThemePreset[],
    };
  },
  computed: {
    fontSelectOptions(): Array<{ value: string; text: string }> {
      return FONT_OPTIONS.map((f) => ({ value: f.id, text: f.label }));
    },
    currentWeightLabel(): string {
      const found = WEIGHT_OPTIONS.find(
        (w) => w.value === this.appearance.fontWeight
      );
      return found ? found.label : "Normal";
    },
  },
  mounted() {
    this.$root.$on("open-settings-tab", (tab: "appearance" | "apikeys") => {
      this.activeTab = tab || "appearance";
      this.$bvModal.show("settings-modal");
    });
  },
  beforeDestroy() {
    this.$root.$off("open-settings-tab");
  },
  methods: {
    onModalShow() {
      this.appearance = loadAppearance();
      this.loadSettings();
    },
    themeCardStyle(preset: ThemePreset) {
      const isSelected = this.appearance.theme === preset.id;
      return {
        backgroundColor: preset.bg,
        color: preset.text,
        border: isSelected
          ? `2px solid ${this.appearance.accentColor}`
          : `1px solid ${preset.border}`,
        borderRadius: "8px",
      };
    },
    selectTheme(theme: ThemeMode) {
      this.appearance.theme = theme;
      if (theme === "terminal" && this.appearance.accentColor === "#38bdf8") {
        this.appearance.accentColor = "#39ff14";
      }
      this.onAppearanceChange();
    },
    selectAccent(hex: string) {
      this.appearance.accentColor = hex;
      this.onAppearanceChange();
    },
    onAppearanceChange() {
      saveAppearance({ ...this.appearance });
    },
    resetAppearance() {
      this.appearance = { ...DEFAULT_APPEARANCE };
      this.onAppearanceChange();
    },
    async loadSettings() {
      this.loading = true;
      this.error = "";
      this.savedMessage = "";
      try {
        const res = await axios.get(`${config.apiUrl}/v2/settings`);
        const list: SettingItem[] = res.data.settings || [];
        this.settings = list;
        const values: Record<string, string> = {};
        const rev: Record<string, boolean> = {};
        for (const item of list) {
          values[item.key] = item.value || "";
          rev[item.key] = false;
        }
        this.formValues = values;
        this.revealed = rev;
      } catch (err) {
        this.error = `Failed to load settings: ${err}`;
      } finally {
        this.loading = false;
      }
    },
    toggleReveal(key: string) {
      this.$set(this.revealed, key, !this.revealed[key]);
    },
    clearField(key: string) {
      this.$set(this.formValues, key, "");
    },
    async saveSettings() {
      this.saving = true;
      this.error = "";
      this.savedMessage = "";
      try {
        const res = await axios.post(`${config.apiUrl}/v2/settings`, {
          values: this.formValues,
        });
        if (res.data && res.data.settings) {
          this.settings = res.data.settings;
        }
        this.savedMessage =
          "API keys saved and applied! Newly configured scanners are ready to run.";
        this.$root.$emit("settings-updated");
      } catch (err) {
        this.error = `Failed to save settings: ${err}`;
      } finally {
        this.saving = false;
      }
    },
  },
});
</script>
