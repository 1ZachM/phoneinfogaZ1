<template>
  <div>
    <b-form @submit.prevent="runScans" class="mt-4">
      <b-form-group id="input-group-1" label-for="input-1">
        <div
          class="d-flex flex-column flex-md-row justify-content-center align-items-stretch align-items-md-center"
        >
          <div class="flex-grow-1 mb-2 mb-md-0" style="max-width: 520px">
            <VuePhoneNumberInput
              v-model="inputNumberVal"
              :default-country-code="selectedCountryCode"
              :disabled="loading"
              :no-use-browser-locale="true"
              @update="updateInputNumber"
              @paste.native="onPasteNumber"
            />
            <small v-if="detectedHint" class="form-text text-info text-left">
              {{ detectedHint }}
            </small>
            <small v-else class="form-text text-muted text-left">
              Type or paste any international number (e.g. +44 7911 123456, +1
              415 555 2671, +33 6 12 34 56 78) — country code is detected
              automatically.
            </small>
          </div>

          <div class="d-flex justify-content-center ml-md-2">
            <b-button
              type="submit"
              size="sm"
              variant="dark"
              :disabled="loading"
              class="mr-2 px-3"
            >
              <b-icon-play-fill></b-icon-play-fill>
              Lookup
            </b-button>

            <b-button
              variant="danger"
              size="sm"
              v-on:click="clearData"
              v-show="number"
              :disabled="loading"
              >Reset
            </b-button>
          </div>
        </div>
      </b-form-group>
    </b-form>

    <b-card
      v-if="isLookup || showInformation"
      header="Information"
      class="mb-3 mt-3 text-center"
    >
      <b-list-group flush>
        <b-list-group-item
          v-for="(value, name) in localData"
          :key="name"
          class="text-left d-flex flex-wrap"
        >
          <h6 class="text-capitalize font-weight-bold m-0 mr-3">
            {{ formatString(name) }}:
          </h6>
          <p class="m-0">{{ value }}</p>
        </b-list-group-item>
      </b-list-group>
    </b-card>

    <b-card v-if="isLookup" header="Scanners" class="text-center">
      <Scanner
        v-for="(scanner, index) in scanners"
        :key="scanner.name + '-' + number + '-' + index"
        :name="scanner.name.charAt(0).toUpperCase() + scanner.name.slice(1)"
        :scanId="scanner.name"
        :description="scanner.description"
      />
    </b-card>
  </div>
</template>

<script lang="ts">
import Vue from "vue";
import { mapMutations, mapState } from "vuex";
import { formatNumber, isValid, formatString, getScanners } from "../utils";
import VuePhoneNumberInput from "vue-phone-number-input";
import Scanner from "../components/Scanner.vue";
import axios, { AxiosResponse } from "axios";
import config from "@/config";
import {
  AsYouType,
  CountryCode,
  parsePhoneNumberFromString,
} from "libphonenumber-js";

interface InputNumberObject {
  countryCallingCode?: string;
  countryCode?: string;
  e164?: string;
  formatInternational?: string;
  formatNational?: string;
  formattedNumber?: string;
  isValid?: boolean;
  nationalNumber?: string;
  phoneNumber?: string;
  type?: string;
  uri?: string;
}

interface ScannerObject {
  name: string;
  description: string;
}

interface Data {
  loading: boolean;
  isLookup: boolean;
  showInformation: boolean;
  selectedCountryCode: string;
  detectedHint: string;
  inputNumber: string;
  inputNumberVal: string;
  isAutoUpdating: boolean;
  scanEvent: Vue;
  scanners: ScannerObject[];
  localData: {
    valid: boolean;
    raw_local: string;
    local: string;
    e164: string;
    international: string;
    countryCode: number;
    country: string;
    carrier: string;
  };
}

export type ScanResponse<T> = AxiosResponse<{
  success: boolean;
  result: T;
  error: string;
}>;

export default Vue.extend({
  components: { Scanner, VuePhoneNumberInput },
  computed: {
    ...mapState(["number"]),
    ...mapMutations(["pushError"]),
  },
  data(): Data {
    return {
      loading: false,
      isLookup: false,
      showInformation: false,
      selectedCountryCode: "US",
      detectedHint: "",
      inputNumber: "",
      inputNumberVal: "",
      isAutoUpdating: false,
      scanEvent: new Vue(),
      scanners: [],
      localData: {
        valid: false,
        raw_local: "",
        local: "",
        e164: "",
        international: "",
        countryCode: 1,
        country: "",
        carrier: "",
      },
    };
  },
  watch: {
    inputNumberVal(newVal: string) {
      if (this.isAutoUpdating) {
        return;
      }
      this.detectAndApplyCountryCode(newVal, false);
    },
  },
  methods: {
    formatString: formatString,
    onPasteNumber(evt: ClipboardEvent) {
      const pasted = evt.clipboardData?.getData("text")?.trim();
      if (!pasted) {
        return;
      }
      const applied = this.detectAndApplyCountryCode(pasted, true);
      if (applied) {
        evt.preventDefault();
      }
    },
    detectAndApplyCountryCode(rawInput: string, isPaste: boolean): boolean {
      const trimmed = (rawInput || "").trim();
      if (!trimmed) {
        this.detectedHint = "";
        return false;
      }

      // Normalize international dialing prefix 00 -> +
      let normalized = trimmed;
      if (normalized.startsWith("00") && normalized.length >= 4) {
        normalized = "+" + normalized.slice(2);
      }

      const startsInternational = normalized.startsWith("+");

      if (startsInternational) {
        // 1. Try full parse first (handles complete typed or pasted numbers)
        const parsed = parsePhoneNumberFromString(normalized);
        if (parsed && parsed.country) {
          this.selectedCountryCode = parsed.country;
          this.inputNumber = parsed.number;
          this.detectedHint = `Auto-detected ${parsed.country} (+${parsed.countryCallingCode})`;
          if (isPaste || parsed.isValid()) {
            this.isAutoUpdating = true;
            this.inputNumberVal = parsed.nationalNumber;
            this.$nextTick(() => {
              this.isAutoUpdating = false;
            });
          }
          return true;
        }

        // 2. Progressive detection while user is typing (e.g. "+44", "+33", "+81")
        const ayt = new AsYouType();
        ayt.input(normalized);
        const partialCountry = ayt.getCountry();
        const callingCode = ayt.getCallingCode();
        if (partialCountry) {
          this.selectedCountryCode = partialCountry;
          this.detectedHint = callingCode
            ? `Auto-detected ${partialCountry} (+${callingCode})`
            : `Auto-detected ${partialCountry}`;
          if (isPaste) {
            const stripped = callingCode
              ? normalized.replace(
                  new RegExp(`^\\+${callingCode}[\\s\\-().]*`),
                  ""
                )
              : normalized.replace(/^\+/, "");
            this.isAutoUpdating = true;
            this.inputNumberVal = stripped;
            this.$nextTick(() => {
              this.isAutoUpdating = false;
            });
          }
          return isPaste;
        }
        return false;
      }

      // 3. No "+" prefix: check if pasted/typed digits include a country code
      // (e.g. "447911123456", "33678342311", "14155552671")
      const digitsOnly = trimmed.replace(/\D/g, "");
      if (digitsOnly.length >= 8) {
        const localParsed = parsePhoneNumberFromString(
          trimmed,
          this.selectedCountryCode as CountryCode
        );
        // Only reinterpret as international if it is NOT already a valid national number
        // for the currently selected country, OR on paste when it has a leading country code
        if (!localParsed || !localParsed.isValid()) {
          const intlParsed = parsePhoneNumberFromString("+" + digitsOnly);
          if (intlParsed && intlParsed.isValid() && intlParsed.country) {
            this.selectedCountryCode = intlParsed.country;
            this.inputNumber = intlParsed.number;
            this.detectedHint = `Auto-detected ${intlParsed.country} (+${intlParsed.countryCallingCode})`;
            this.isAutoUpdating = true;
            this.inputNumberVal = intlParsed.nationalNumber;
            this.$nextTick(() => {
              this.isAutoUpdating = false;
            });
            return true;
          }
        }
      }

      return false;
    },
    clearData() {
      this.isLookup = false;
      this.showInformation = false;
      this.detectedHint = "";
      this.$store.commit("resetState");
    },
    async runScans(): Promise<void> {
      this.clearData();

      // Re-resolve candidate number in case user typed a raw +E164 and pressed Enter immediately
      let candidate = this.inputNumber;
      const raw = (this.inputNumberVal || "").trim();
      if (raw.startsWith("+") || raw.startsWith("00")) {
        const norm = raw.startsWith("00") ? "+" + raw.slice(2) : raw;
        const parsed = parsePhoneNumberFromString(norm);
        if (parsed) {
          candidate = parsed.number;
        } else {
          candidate = norm;
        }
      }

      if (!isValid(candidate)) {
        this.$store.commit("pushError", { message: "Number is not valid." });
        return;
      }

      this.loading = true;

      this.$store.commit("setNumber", formatNumber(candidate));

      try {
        const res = await axios.post(`${config.apiUrl}/v2/numbers`, {
          number: this.$store.state.number,
        });

        this.localData = res.data;

        if (this.localData.valid) {
          this.getScanners();
          this.isLookup = true;
        } else {
          this.showInformation = true;
        }
      } catch (error) {
        this.$store.commit("pushError", { message: error });
      }

      this.loading = false;
    },
    updateInputNumber(val: InputNumberObject) {
      if (val.countryCode && !this.isAutoUpdating) {
        this.selectedCountryCode = val.countryCode;
      }
      if (val.e164) {
        this.inputNumber = val.e164;
      } else if (val.formattedNumber) {
        this.inputNumber = val.formattedNumber;
      } else {
        this.inputNumber = "";
      }
    },
    async getScanners() {
      try {
        this.scanners = await getScanners();
      } catch (error) {
        this.$store.commit("pushError", { message: error });
      }
    },
  },
});
</script>

<style src="vue-phone-number-input/dist/vue-phone-number-input.css"></style>
