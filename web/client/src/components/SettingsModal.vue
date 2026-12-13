<template>
  <b-modal
    id="settings-modal"
    title="Settings & API Keys"
    size="lg"
    scrollable
    @show="loadSettings"
    @ok.prevent="saveSettings"
    ok-title="Save API Keys"
    ok-variant="dark"
    cancel-title="Close"
  >
    <p class="text-muted small mb-3">
      Configure API keys for worldwide phone lookup providers. Offline
      <strong>Global Metadata</strong>, <strong>OSINT Directories</strong>,
      <strong>Google Search</strong>, and <strong>OVH</strong> work without any
      API key.
    </p>

    <div v-if="loading" class="text-center py-4">
      <b-spinner small class="mr-2"></b-spinner> Loading settings…
    </div>

    <b-alert v-if="error" show variant="danger" dismissible @dismissed="error = ''">
      {{ error }}
    </b-alert>

    <b-alert v-if="savedMessage" show variant="success" dismissible @dismissed="savedMessage = ''">
      {{ savedMessage }}
    </b-alert>

    <div v-if="!loading">
      <b-form-group
        v-for="item in settings"
        :key="item.key"
        class="mb-3 pb-2 border-bottom"
      >
        <div class="d-flex justify-content-between align-items-center mb-1 flex-wrap">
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
    </div>

    <template #modal-footer="{ ok, cancel }">
      <b-button variant="outline-secondary" @click="cancel()">Close</b-button>
      <b-button variant="dark" :disabled="saving || loading" @click="ok()">
        <b-spinner v-if="saving" small class="mr-1"></b-spinner>
        {{ saving ? "Saving…" : "Save API Keys" }}
      </b-button>
    </template>
  </b-modal>
</template>

<script lang="ts">
import Vue from "vue";
import axios from "axios";
import config from "@/config";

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

export default Vue.extend({
  name: "SettingsModal",
  data() {
    return {
      loading: false,
      saving: false,
      error: "",
      savedMessage: "",
      settings: [] as SettingItem[],
      formValues: {} as Record<string, string>,
      revealed: {} as Record<string, boolean>,
    };
  },
  methods: {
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
