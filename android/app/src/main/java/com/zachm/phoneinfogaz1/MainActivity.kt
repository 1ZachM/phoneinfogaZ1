package com.zachm.phoneinfogaz1

import android.annotation.SuppressLint
import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.os.Bundle
import android.os.Message
import android.view.View
import android.webkit.JavascriptInterface
import android.webkit.WebChromeClient
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Toast
import androidx.activity.OnBackPressedCallback
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import com.zachm.phoneinfogaz1.bridge.mobile.Mobile
import com.zachm.phoneinfogaz1.databinding.ActivityMainBinding
import java.util.concurrent.Executors

class MainActivity : AppCompatActivity() {

    private lateinit var binding: ActivityMainBinding
    private val executor = Executors.newSingleThreadExecutor()
    private var serverUrl: String? = null
    private var pageLoaded = false

    companion object {
        private const val PREFS_NAME = "phoneinfoga_prefs"
        private const val PREF_THEME_NAME = "ui_theme_name"
        private const val PREF_BG_HEX = "ui_bg_hex"
        private const val PREF_TOOLBAR_HEX = "ui_toolbar_hex"
        private const val PREF_ACCENT_HEX = "ui_accent_hex"
        private const val PREF_IS_DARK = "ui_is_dark"

        private val LEGACY_KEYS = listOf(
            "NUMVERIFY_API_KEY",
            "GOOGLE_API_KEY",
            "GOOGLECSE_CX",
            "GOOGLECSE_MAX_RESULTS"
        )
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        binding = ActivityMainBinding.inflate(layoutInflater)
        setContentView(binding.root)

        applySystemBarInsets()
        applySavedNativeTheme()
        setupToolbar()
        setupWebView()
        setupBackNavigation()

        binding.retryButton.setOnClickListener {
            startEmbeddedServer()
        }

        startEmbeddedServer()
    }

    /**
     * Ensures content, WebView, and Settings modal buttons never draw underneath
     * the Android status bar, display cutout, IME keyboard, or bottom navigation chin.
     */
    private fun applySystemBarInsets() {
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { view, windowInsets ->
            val insets = windowInsets.getInsets(
                WindowInsetsCompat.Type.systemBars()
                    or WindowInsetsCompat.Type.displayCutout()
                    or WindowInsetsCompat.Type.ime()
            )
            view.setPadding(insets.left, insets.top, insets.right, insets.bottom)
            WindowInsetsCompat.CONSUMED
        }
        ViewCompat.requestApplyInsets(binding.root)
    }

    private fun applySavedNativeTheme() {
        val prefs = getSharedPreferences(PREFS_NAME, MODE_PRIVATE)
        val theme = prefs.getString(PREF_THEME_NAME, "dark") ?: "dark"
        val bgHex = prefs.getString(PREF_BG_HEX, "#0f172a") ?: "#0f172a"
        val toolbarHex = prefs.getString(PREF_TOOLBAR_HEX, "#0f172a") ?: "#0f172a"
        val accentHex = prefs.getString(PREF_ACCENT_HEX, "#38bdf8") ?: "#38bdf8"
        val isDark = prefs.getBoolean(PREF_IS_DARK, true)
        applyNativeThemeColors(theme, bgHex, toolbarHex, accentHex, isDark)
    }

    @Suppress("DEPRECATION")
    private fun applyNativeThemeColors(
        theme: String,
        bgHex: String,
        toolbarHex: String,
        accentHex: String,
        isDark: Boolean
    ) {
        val bgColor = parseColorSafe(bgHex, Color.parseColor("#0F172A"))
        val toolbarColor = parseColorSafe(toolbarHex, Color.parseColor("#0F172A"))
        val accentColor = parseColorSafe(accentHex, Color.parseColor("#38BDF8"))

        binding.root.setBackgroundColor(bgColor)
        binding.webView.setBackgroundColor(bgColor)
        binding.loadingContainer.setBackgroundColor(bgColor)
        binding.errorContainer.setBackgroundColor(bgColor)
        binding.toolbar.setBackgroundColor(toolbarColor)

        if (theme == "terminal") {
            binding.toolbar.setTitleTextColor(Color.parseColor("#39FF14"))
            binding.toolbar.setSubtitleTextColor(Color.parseColor("#00F5D4"))
        } else {
            binding.toolbar.setTitleTextColor(Color.WHITE)
            binding.toolbar.setSubtitleTextColor(
                if (isDark) accentColor else Color.parseColor("#CBD5E1")
            )
        }

        val textColor = if (isDark) Color.parseColor("#F1F5F9") else Color.parseColor("#0F172A")
        binding.statusText.setTextColor(textColor)
        binding.errorText.setTextColor(textColor)

        window.statusBarColor = toolbarColor
        window.navigationBarColor = bgColor
        val insetsController = WindowInsetsControllerCompat(window, window.decorView)
        insetsController.isAppearanceLightStatusBars = false
        insetsController.isAppearanceLightNavigationBars = !isDark
    }

    private fun parseColorSafe(hex: String, fallback: Int): Int {
        return try {
            Color.parseColor(hex)
        } catch (_: Exception) {
            fallback
        }
    }

    private inner class AndroidThemeBridge {
        @JavascriptInterface
        fun applyTheme(
            theme: String,
            bgHex: String,
            toolbarHex: String,
            accentHex: String,
            isDark: Boolean
        ) {
            getSharedPreferences(PREFS_NAME, MODE_PRIVATE)
                .edit()
                .putString(PREF_THEME_NAME, theme)
                .putString(PREF_BG_HEX, bgHex)
                .putString(PREF_TOOLBAR_HEX, toolbarHex)
                .putString(PREF_ACCENT_HEX, accentHex)
                .putBoolean(PREF_IS_DARK, isDark)
                .apply()

            runOnUiThread {
                applyNativeThemeColors(theme, bgHex, toolbarHex, accentHex, isDark)
            }
        }
    }

    private fun setupToolbar() {
        binding.toolbar.setOnMenuItemClickListener { item ->
            when (item.itemId) {
                R.id.action_settings -> {
                    openSettingsMenu()
                    true
                }
                R.id.action_reload -> {
                    if (serverUrl != null) {
                        binding.webView.reload()
                    } else {
                        startEmbeddedServer()
                    }
                    true
                }
                R.id.action_open_browser -> {
                    serverUrl?.let { openExternalUrl(Uri.parse(it)) }
                    true
                }
                else -> false
            }
        }
    }

    private fun openSettingsMenu() {
        if (pageLoaded) {
            binding.webView.evaluateJavascript(
                "window.openPhoneInfogaSettings && window.openPhoneInfogaSettings();",
                null
            )
        } else {
            Toast.makeText(this, "Engine is still starting…", Toast.LENGTH_SHORT).show()
        }
    }

    @SuppressLint("SetJavaScriptEnabled")
    private fun setupWebView() {
        binding.webView.addJavascriptInterface(AndroidThemeBridge(), "AndroidThemeBridge")

        binding.webView.settings.apply {
            javaScriptEnabled = true
            domStorageEnabled = true
            useWideViewPort = true
            loadWithOverviewMode = true
            builtInZoomControls = false
            displayZoomControls = false
            setSupportMultipleWindows(true)
            javaScriptCanOpenWindowsAutomatically = true
        }

        binding.webView.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(
                view: WebView?,
                request: WebResourceRequest?
            ): Boolean {
                val uri = request?.url ?: return false
                if (isLocalServerUri(uri)) {
                    return false
                }
                openExternalUrl(uri)
                return true
            }

            override fun onPageFinished(view: WebView?, url: String?) {
                super.onPageFinished(view, url)
                pageLoaded = true
                binding.loadingContainer.visibility = View.GONE
                binding.errorContainer.visibility = View.GONE
                binding.webView.visibility = View.VISIBLE
            }
        }

        binding.webView.webChromeClient = object : WebChromeClient() {
            override fun onCreateWindow(
                view: WebView?,
                isDialog: Boolean,
                isUserGesture: Boolean,
                resultMsg: Message?
            ): Boolean {
                val tempWebView = WebView(this@MainActivity)
                tempWebView.webViewClient = object : WebViewClient() {
                    override fun shouldOverrideUrlLoading(
                        v: WebView?,
                        request: WebResourceRequest?
                    ): Boolean {
                        request?.url?.let { uri ->
                            if (isLocalServerUri(uri)) {
                                binding.webView.loadUrl(uri.toString())
                            } else {
                                openExternalUrl(uri)
                            }
                        }
                        v?.destroy()
                        return true
                    }
                }
                val transport = resultMsg?.obj as? WebView.WebViewTransport ?: return false
                transport.webView = tempWebView
                resultMsg.sendToTarget()
                return true
            }
        }
    }

    private fun setupBackNavigation() {
        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() {
                if (binding.webView.canGoBack()) {
                    binding.webView.goBack()
                } else {
                    isEnabled = false
                    onBackPressedDispatcher.onBackPressed()
                }
            }
        })
    }

    private fun initPersistentConfig() {
        val prefs = getSharedPreferences(PREFS_NAME, MODE_PRIVATE)
        LEGACY_KEYS.forEach { key ->
            val value = prefs.getString(key, "") ?: ""
            if (value.isNotBlank()) {
                try {
                    Mobile.setEnv(key, value)
                } catch (_: Exception) {
                }
            }
        }
        try {
            Mobile.setConfigDir(filesDir.absolutePath)
        } catch (_: Exception) {
        }
    }

    private fun startEmbeddedServer() {
        pageLoaded = false
        binding.loadingContainer.visibility = View.VISIBLE
        binding.errorContainer.visibility = View.GONE
        binding.webView.visibility = View.GONE

        executor.execute {
            try {
                initPersistentConfig()
                val url = Mobile.startServer(5000L)
                val version = Mobile.version()
                runOnUiThread {
                    serverUrl = url
                    binding.toolbar.subtitle = "$version • ${Uri.parse(url).authority}"
                    binding.webView.loadUrl(url)
                }
            } catch (e: Exception) {
                runOnUiThread {
                    binding.loadingContainer.visibility = View.GONE
                    binding.errorContainer.visibility = View.VISIBLE
                    binding.errorText.text = "Failed to start PhoneInfoga engine:\n${e.message}"
                }
            }
        }
    }

    private fun isLocalServerUri(uri: Uri): Boolean {
        val host = uri.host ?: return false
        return host == "127.0.0.1" || host == "localhost"
    }

    private fun openExternalUrl(uri: Uri) {
        try {
            startActivity(Intent(Intent.ACTION_VIEW, uri))
        } catch (_: Exception) {
            Toast.makeText(this, "No browser app found to open link", Toast.LENGTH_SHORT).show()
        }
    }

    override fun onDestroy() {
        if (isFinishing) {
            executor.execute {
                try {
                    Mobile.stopServer()
                } catch (_: Exception) {
                }
            }
        }
        executor.shutdown()
        super.onDestroy()
    }
}
