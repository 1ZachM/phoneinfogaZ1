<template>
  <b-container class="mb-3 pb-3 border-bottom scanner-row">
    <b-row align-h="between" align-v="center" class="px-1">
      <div class="text-left mr-2" style="flex: 1; min-width: 180px">
        <h5 class="mb-0 font-weight-bold scanner-title">{{ displayName }}</h5>
        <small v-if="description" class="text-muted">{{ description }}</small>
      </div>
      <div class="d-flex align-items-center mt-2 mt-sm-0">
        <b-button
          v-if="!error && !loading && !data"
          @click="runScan"
          variant="dark"
          size="sm"
          >Run</b-button
        >
        <b-button
          v-if="data && !loading"
          v-b-toggle="collapseId"
          variant="outline-dark"
          size="sm"
          class="mr-1"
          >Toggle Results</b-button
        >
        <b-button
          v-if="data && !loading"
          @click="runScan"
          variant="outline-secondary"
          size="sm"
          >Re-run</b-button
        >
        <b-spinner v-if="loading && !error" type="grow" small></b-spinner>
      </div>
    </b-row>

    <div v-if="error && !loading" class="mt-2 text-left">
      <b-alert
        class="m-0 py-2 px-3 d-flex justify-content-between align-items-center flex-wrap"
        show
        :variant="dryrunError ? 'warning' : 'danger'"
        fade
      >
        <span class="small mr-2">{{ error }}</span>
        <div>
          <b-button
            v-if="dryrunError"
            @click="$root.$emit('open-settings-tab', 'apikeys')"
            variant="dark"
            size="sm"
            >Set API Key</b-button
          >
          <b-button v-else @click="runScan" variant="danger" size="sm"
            >Retry</b-button
          >
        </div>
      </b-alert>
    </div>

    <b-collapse :id="collapseId" class="mt-2 text-left">
      <div v-if="linkGroups.length > 0" class="mb-2">
        <div v-for="group in linkGroups" :key="group.title" class="mb-3">
          <h6 class="font-weight-bold text-uppercase small text-muted mb-2">
            {{ group.title }}
          </h6>
          <div class="d-flex flex-wrap">
            <a
              v-for="(link, idx) in group.links"
              :key="idx"
              :href="link.url"
              target="_blank"
              rel="noopener noreferrer"
              class="btn btn-sm btn-outline-primary osint-link-btn mr-2 mb-2"
            >
              {{ link.label }} ↗
            </a>
          </div>
        </div>
      </div>

      <b-button
        v-if="linkGroups.length > 0"
        size="sm"
        variant="link"
        class="p-0 mb-2 small"
        @click="showRawJson = !showRawJson"
      >
        {{ showRawJson ? "Hide Raw JSON" : "Show Raw JSON" }}
      </b-button>

      <JsonViewer
        v-if="data && (linkGroups.length === 0 || showRawJson)"
        :value="data"
        :expand-depth="2"
      ></JsonViewer>
    </b-collapse>
  </b-container>
</template>

<script lang="ts">
import { Component, Vue, Prop } from "vue-property-decorator";
import axios from "axios";
import { mapState, mapMutations } from "vuex";
import JsonViewer from "vue-json-viewer";
import config from "@/config";

interface ClickableLink {
  label: string;
  url: string;
}

interface LinkGroup {
  title: string;
  links: ClickableLink[];
}

const DISPLAY_NAMES: Record<string, string> = {
  globalmetadata: "Global Metadata (Offline)",
  osintlinks: "Worldwide OSINT & Directories",
  googlesearch: "Google Search Dorks",
  ovh: "OVH Telecom (FR)",
  numlookupapi: "NumLookupAPI (Global)",
  veriphone: "Veriphone (Global)",
  abstractapi: "AbstractAPI (Global)",
  ipqualityscore: "IPQualityScore Fraud & Caller ID",
  twilio: "Twilio Lookup v2 (Global)",
  numverify: "Numverify (Global)",
  googlecse: "Google Custom Search (CSE)",
};

@Component({
  components: {
    JsonViewer,
  },
})
export default class Scanner extends Vue {
  data: Record<string, unknown> | null = null;
  loading = false;
  dryrunError = false;
  error: unknown = null;
  showRawJson = false;
  computed = {
    ...mapState(["number"]),
    ...mapMutations(["pushError"]),
  };

  @Prop() scanId!: string;
  @Prop() name!: string;
  @Prop({ default: "" }) description!: string;

  collapseId = "scanner-collapse-" + this.scanId;

  get displayName(): string {
    return DISPLAY_NAMES[this.scanId] || this.name;
  }

  get linkGroups(): LinkGroup[] {
    if (!this.data || typeof this.data !== "object") {
      return [];
    }
    const groups: LinkGroup[] = [];
    for (const [key, val] of Object.entries(this.data)) {
      if (!Array.isArray(val) || val.length === 0) {
        continue;
      }
      const links: ClickableLink[] = [];
      for (const item of val) {
        if (
          item &&
          typeof item === "object" &&
          typeof (item as Record<string, unknown>).url === "string"
        ) {
          const rec = item as Record<string, string>;
          const label = rec.source || rec.title || rec.dork || rec.url;
          links.push({ label, url: rec.url });
        }
      }
      if (links.length > 0) {
        const title = key.replace(/_/g, " ");
        groups.push({ title, links });
      }
    }
    return groups;
  }

  mounted(): void {
    this.dryRun();
    this.$root.$on("settings-updated", this.onSettingsUpdated);
  }

  beforeDestroy(): void {
    this.$root.$off("settings-updated", this.onSettingsUpdated);
  }

  private onSettingsUpdated(): void {
    if (this.dryrunError) {
      this.dryrunError = false;
      this.error = null;
      this.dryRun();
    }
  }

  private async dryRun(): Promise<void> {
    try {
      const res = await axios.post(
        `${config.apiUrl}/v2/scanners/${this.scanId}/dryrun`,
        {
          number: this.$store.state.number,
        },
        {
          validateStatus: () => true,
        }
      );

      if (!res.data.success && res.data.error) {
        throw res.data.error;
      }
      this.dryrunError = false;
      this.error = null;
    } catch (error: unknown) {
      this.dryrunError = true;
      this.error = error;
    }
  }

  private async runScan(): Promise<void> {
    this.error = null;
    this.loading = true;
    try {
      const res = await axios.post(
        `${config.apiUrl}/v2/scanners/${this.scanId}/run`,
        {
          number: this.$store.state.number,
        },
        {
          validateStatus: () => true,
        }
      );

      if (!res.data.success && res.data.error) {
        throw res.data.error;
      }
      const wasEmpty = this.data === null;
      this.data = res.data.result;
      if (wasEmpty) {
        this.$root.$emit("bv::toggle::collapse", this.collapseId);
      }
    } catch (error) {
      this.error = error;
    }

    this.loading = false;
  }
}
</script>
