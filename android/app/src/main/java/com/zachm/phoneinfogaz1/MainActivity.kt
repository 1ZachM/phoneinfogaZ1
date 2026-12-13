package com.zachm.phoneinfogaz1

import android.annotation.SuppressLint
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.os.Message
import android.view.LayoutInflater
import android.view.View
import android.webkit.WebChromeClient
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Toast
import androidx.activity.OnBackPressedCallback
import androidx.appcompat.app.AppCompatActivity
import com.google.android.material.dialog.MaterialAlertDialogBuilder
import com.google.android.material.textfield.TextInputEditText
import com.zachm.phoneinfogaz1.bridge.mobile.Mobile
import com.zachm.phoneinfogaz1.databinding.ActivityMainBinding
import java.util.concurrent.Executors

class MainActivity : AppCompatActivity() {

    private lateinit var binding: ActivityMainBinding
    private val executor = Executors.newSingleThreadExecutor()
    private var serverUrl: String? = null

    companion object {
        private const val PREFS_NAME = "phoneinfoga_prefs"
        private const val KEY_NUMVERIFY = "NUMVERIFY_API_KEY"
        private const val KEY_GOOGLE_API = "GOOGLE_API_KEY"
        private const val KEY_GOOGLE_CX = "GOOGLECSE_CX"
        private const val KEY_GOOGLE_MAX = "GOOGLECSE_MAX_RESULTS"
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
                R.id.action_reload -> {
                    if (serverUrl != null) {
                        binding.webView.reload()
                    } else {
                        startEmbeddedServer()
                    }
                    true
                }
                R.id.action_settings -> {
                    showSettingsDialog()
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

    private fun applySavedEnvVars() {
        val prefs = getSharedPreferences(PREFS_NAME, MODE_PRIVATE)
        listOf(KEY_NUMVERIFY, KEY_GOOGLE_API, KEY_GOOGLE_CX, KEY_GOOGLE_MAX).forEach { key ->
            val value = prefs.getString(key, "") ?: ""
            try {
                Mobile.setEnv(key, value)
            } catch (_: Exception) {
                // Ignore unset errors
            }
        }
    }

    private fun startEmbeddedServer() {
        binding.loadingContainer.visibility = View.VISIBLE
        binding.errorContainer.visibility = View.GONE
        binding.webView.visibility = View.GONE

        executor.execute {
            try {
                applySavedEnvVars()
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

    private fun showSettingsDialog() {
        val view = LayoutInflater.from(this).inflate(R.layout.dialog_settings, null)
        val inputNumverify = view.findViewById<TextInputEditText>(R.id.inputNumverifyKey)
        val inputGoogleApi = view.findViewById<TextInputEditText>(R.id.inputGoogleApiKey)
        val inputGoogleCx = view.findViewById<TextInputEditText>(R.id.inputGoogleCseCx)
        val inputGoogleMax = view.findViewById<TextInputEditText>(R.id.inputGoogleCseMaxResults)

        val prefs = getSharedPreferences(PREFS_NAME, MODE_PRIVATE)
        inputNumverify.setText(prefs.getString(KEY_NUMVERIFY, ""))
        inputGoogleApi.setText(prefs.getString(KEY_GOOGLE_API, ""))
        inputGoogleCx.setText(prefs.getString(KEY_GOOGLE_CX, ""))
        inputGoogleMax.setText(prefs.getString(KEY_GOOGLE_MAX, ""))

        MaterialAlertDialogBuilder(this)
            .setTitle(R.string.settings_title)
            .setView(view)
            .setPositiveButton("Save") { _, _ ->
                val numverify = inputNumverify.text?.toString()?.trim() ?: ""
                val googleApi = inputGoogleApi.text?.toString()?.trim() ?: ""
                val googleCx = inputGoogleCx.text?.toString()?.trim() ?: ""
                val googleMax = inputGoogleMax.text?.toString()?.trim() ?: ""

                prefs.edit()
                    .putString(KEY_NUMVERIFY, numverify)
                    .putString(KEY_GOOGLE_API, googleApi)
                    .putString(KEY_GOOGLE_CX, googleCx)
                    .putString(KEY_GOOGLE_MAX, googleMax)
                    .apply()

                executor.execute {
                    try {
                        Mobile.setEnv(KEY_NUMVERIFY, numverify)
                        Mobile.setEnv(KEY_GOOGLE_API, googleApi)
                        Mobile.setEnv(KEY_GOOGLE_CX, googleCx)
                        Mobile.setEnv(KEY_GOOGLE_MAX, googleMax)
                        runOnUiThread {
                            Toast.makeText(this, R.string.settings_saved, Toast.LENGTH_SHORT).show()
                        }
                    } catch (e: Exception) {
                        runOnUiThread {
                            Toast.makeText(this, "Error applying keys: ${e.message}", Toast.LENGTH_LONG).show()
                        }
                    }
                }
            }
            .setNegativeButton("Cancel", null)
            .show()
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
