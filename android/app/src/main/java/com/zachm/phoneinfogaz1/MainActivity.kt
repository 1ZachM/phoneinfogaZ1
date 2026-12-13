package com.zachm.phoneinfogaz1

import android.annotation.SuppressLint
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.os.Message
import android.view.View
import android.webkit.WebChromeClient
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Toast
import androidx.activity.OnBackPressedCallback
import androidx.appcompat.app.AppCompatActivity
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

        setupToolbar()
        setupWebView()
        setupBackNavigation()

        binding.retryButton.setOnClickListener {
            startEmbeddedServer()
        }

        startEmbeddedServer()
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
        // Migrate any keys saved in SharedPreferences from v2.11.0-z1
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
        // Load persistent settings.json from app-private filesDir (overrides legacy prefs if present)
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
