package dev.cinedeck.os

import android.app.Activity
import android.app.Dialog
import android.content.res.Configuration
import java.util.Locale
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.ColorDrawable
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.os.Bundle
import android.provider.Settings
import android.text.TextUtils
import android.view.Gravity
import android.view.KeyEvent
import android.view.View
import android.view.ViewGroup
import android.view.ViewGroup.LayoutParams.MATCH_PARENT
import android.view.ViewGroup.LayoutParams.WRAP_CONTENT
import android.view.Window
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextClock
import android.widget.TextView
import android.widget.Toast
import dev.cinedeck.os.UiKit.dp
import java.util.concurrent.Executors

class MainActivity : Activity() {

    private val languages = linkedMapOf(
        "en" to "English", "vi" to "Tiếng Việt", "zh" to "简体中文", "ja" to "日本語",
        "ko" to "한국어", "es" to "Español", "fr" to "Français", "de" to "Deutsch",
        "pt" to "Português", "th" to "ไทย"
    )
    private lateinit var language: String
    private val catalog = Executors.newSingleThreadExecutor()
    private val io = Executors.newSingleThreadExecutor()
    private val prefs by lazy { createDeviceProtectedStorageContext().getSharedPreferences("cinedeck_os", MODE_PRIVATE) }

    private lateinit var controlCenter: ControlCenter
    private lateinit var sectionsHost: LinearLayout
    private lateinit var hudText: TextView

    private var showHidden = false
    private var lastFocusedPkg: String? = null

    private var active = false
    private var dirty = true
    private var revision = 0
    private val refresh = Runnable { loadApps() }

    override fun attachBaseContext(base: Context) {
        val storage = base.createDeviceProtectedStorageContext()
        val saved = storage.getSharedPreferences("cinedeck_os", MODE_PRIVATE).getString("language", "en")
        language = languages.keys.firstOrNull { it == saved } ?: "en"
        val config = Configuration(base.resources.configuration)
        val locale = Locale.forLanguageTag(language)
        Locale.setDefault(locale)
        config.setLocale(locale)
        super.attachBaseContext(base.createConfigurationContext(config))
    }

    private val pkgReceiver = object : BroadcastReceiver() {
        override fun onReceive(context: Context, intent: Intent) {
            reloadApps(250L)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        migratePreferences()
        controlCenter = ControlCenter(
            activity = this,
            io = io,
            onTelemetry = { updateHud(it) },
            onPackagesChanged = { reloadApps() }
        )

        setContentView(buildRootView())
        if (android.os.Build.VERSION.SDK_INT >= 33) {
            onBackInvokedDispatcher.registerOnBackInvokedCallback(
                android.window.OnBackInvokedDispatcher.PRIORITY_DEFAULT
            ) { handleBack() }
        }

        registerReceiver(pkgReceiver, IntentFilter().apply {
            addAction(Intent.ACTION_PACKAGE_ADDED)
            addAction(Intent.ACTION_PACKAGE_REMOVED)
            addAction(Intent.ACTION_PACKAGE_CHANGED)
            addAction(Intent.ACTION_PACKAGE_REPLACED)
            addDataScheme("package")
        })
    }

    private fun migratePreferences() {
        if (!prefs.contains("hidden_pkgs") && getSystemService(android.os.UserManager::class.java).isUserUnlocked) {
            val old = getSharedPreferences("cinedeck_os", MODE_PRIVATE)
            prefs.edit().putStringSet("hidden_pkgs", old.getStringSet("hidden_pkgs", emptySet())).apply()
        }
    }

    override fun onResume() {
        super.onResume()
        active = true
        if (dirty) reloadApps()
        controlCenter.start()
    }

    override fun onPause() {
        active = false
        sectionsHost.removeCallbacks(refresh)
        controlCenter.stop()
        super.onPause()
    }

    override fun onDestroy() {
        runCatching { unregisterReceiver(pkgReceiver) }
        controlCenter.stop()
        catalog.shutdownNow()
        io.shutdownNow()
        super.onDestroy()
    }

    override fun onKeyUp(keyCode: Int, event: KeyEvent): Boolean {
        if (keyCode == KeyEvent.KEYCODE_MENU) {
            controlCenter.open()
            return true
        }
        return super.onKeyUp(keyCode, event)
    }

    // Legacy TV remotes on API 26–32. API 33+ uses the dispatcher registered in onCreate.
    @android.annotation.SuppressLint("GestureBackNavigation")
    @Deprecated("Legacy Android back dispatch")
    override fun onBackPressed() = handleBack()

    private fun handleBack() {
        if (showHidden) {
            showHidden = false
            reloadApps()
            Toast.makeText(this, getString(R.string.hide_again), Toast.LENGTH_SHORT).show()
        }
    }

    private fun buildRootView(): View {
        val root = FrameLayout(this).apply {
            background = UiKit.cinemaBackground()
            clipChildren = false
            clipToPadding = false
        }

        val page = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(48), dp(22), dp(48), dp(24))
            clipChildren = false
            clipToPadding = false
        }

        // === TOP HEADER (Clock left, HUD center, Action icons right) ===
        val header = FrameLayout(this).apply {
            clipChildren = false
            clipToPadding = false
        }

        val clockBox = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
        }
        clockBox.addView(TextClock(this).apply {
            format24Hour = "HH:mm"
            format12Hour = "HH:mm"
            textSize = 36f
            typeface = Typeface.create("sans-serif", Typeface.BOLD)
            setTextColor(0xFFF5F7FA.toInt())
            includeFontPadding = false
        })
        clockBox.addView(TextClock(this).apply {
            format24Hour = getString(R.string.date_pattern)
            format12Hour = getString(R.string.date_pattern)
            textSize = 13f
            setTextColor(0xFF9BA4B8.toInt())
        })
        header.addView(clockBox, FrameLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT, Gravity.START or Gravity.CENTER_VERTICAL))

        // Center Telemetry HUD Pill
        val hudPill = LinearLayout(this).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            isFocusable = false
            setPadding(dp(12), dp(6), dp(14), dp(6))
            background = UiKit.roundedRect(this@MainActivity, 0xCC121620.toInt(), 99, 0x30FFFFFF, 1)
        }
        hudText = TextView(this).apply {
            textSize = 14f
            typeface = Typeface.create("sans-serif-medium", Typeface.NORMAL)
            setTextColor(0xFFE5EAF5.toInt())
            setSingleLine(true)
        }
        hudPill.addView(ImageView(this).apply {
            setImageResource(R.drawable.ic_launcher_cinedeck)
        }, LinearLayout.LayoutParams(dp(28), dp(28)).apply { marginEnd = dp(6) })
        updateHud(DeviceTelemetry())
        hudPill.addView(hudText, LinearLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT))
        header.addView(hudPill, FrameLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT, Gravity.CENTER))

        // Top-right quick icon buttons
        val iconRow = LinearLayout(this).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            clipChildren = false
            clipToPadding = false
        }
        fun addTopIcon(resId: Int, desc: String, isLast: Boolean, onClick: () -> Unit) {
            val btn = FrameLayout(this).apply {
                contentDescription = desc
                isFocusable = true
                isClickable = true
                val idleBg = UiKit.roundedRect(this@MainActivity, 0x00000000, 99)
                val litBg = UiKit.roundedRect(this@MainActivity, 0xFF374C65.toInt(), 99, 0xFFFFBC56.toInt(), 2)
                background = idleBg
                val iv = ImageView(this@MainActivity).apply {
                    setImageResource(resId)
                    setColorFilter(0xFFD5DCEB.toInt())
                    scaleType = ImageView.ScaleType.FIT_CENTER
                }
                addView(iv, FrameLayout.LayoutParams(dp(18), dp(18), Gravity.CENTER))
                setOnFocusChangeListener { v, focused ->
                    v.background = if (focused) litBg else idleBg
                    iv.setColorFilter(if (focused) 0xFFFFFFFF.toInt() else 0xFFD5DCEB.toInt())
                    v.animate()
                        .scaleX(if (focused) 1.14f else 1f)
                        .scaleY(if (focused) 1.14f else 1f)
                        .setDuration(130)
                        .setInterpolator(UiKit.DECEL)
                        .start()
                }
                setOnClickListener { onClick() }
            }
            iconRow.addView(btn, LinearLayout.LayoutParams(dp(38), dp(38)).apply {
                if (!isLast) marginEnd = dp(8)
            })
        }

        val languageButton = TextView(this).apply {
            text = language.uppercase(Locale.ROOT)
            textSize = 13f
            gravity = Gravity.CENTER
            typeface = Typeface.DEFAULT_BOLD
            contentDescription = getString(R.string.language)
            setTextColor(0xFFF5F7FA.toInt())
            UiKit.styleControlCard(this@MainActivity, this, 20)
            setOnClickListener { chooseLanguage() }
        }
        iconRow.addView(languageButton, LinearLayout.LayoutParams(dp(48), dp(36)).apply { marginEnd = dp(8) })

        addTopIcon(R.drawable.ic_cinedeck_wifi, "Wi-Fi", false) {
            runCatching { startActivity(Intent(Settings.ACTION_WIFI_SETTINGS)) }
        }
        addTopIcon(R.drawable.ic_cinedeck_sliders, getString(R.string.center), false) {
            controlCenter.open()
        }
        addTopIcon(R.drawable.ic_cinedeck_apps, getString(R.string.toggle_hidden), false) {
            showHidden = !showHidden
            reloadApps()
            Toast.makeText(
                this,
                if (showHidden) getString(R.string.showing) else getString(R.string.hiding),
                Toast.LENGTH_SHORT
            ).show()
        }
        addTopIcon(R.drawable.ic_cinedeck_gear, getString(R.string.settings), true) {
            runCatching { startActivity(Intent(Settings.ACTION_SETTINGS)) }
        }
        header.addView(iconRow, FrameLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT, Gravity.END or Gravity.CENTER_VERTICAL))

        page.addView(header, LinearLayout.LayoutParams(MATCH_PARENT, WRAP_CONTENT).apply {
            bottomMargin = dp(16)
        })

        // === SCROLLABLE 3-GROUP SYMMETRICAL 5-COLUMN GRID ===
        sectionsHost = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            clipChildren = false
            clipToPadding = false
            setPadding(dp(4), dp(4), dp(4), dp(12))
        }
        val scroller = ScrollView(this).apply {
            isVerticalScrollBarEnabled = false
            clipChildren = true
            clipToPadding = false
            addView(sectionsHost, FrameLayout.LayoutParams(MATCH_PARENT, WRAP_CONTENT))
        }
        page.addView(scroller, LinearLayout.LayoutParams(MATCH_PARENT, 0, 1f))

        root.addView(page, FrameLayout.LayoutParams(MATCH_PARENT, MATCH_PARENT))
        return root
    }

    private fun chooseLanguage() {
        val dialog = Dialog(this)
        dialog.requestWindowFeature(Window.FEATURE_NO_TITLE)
        dialog.window?.setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT))
        val panel = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(20), dp(16), dp(20), dp(20))
            background = UiKit.roundedRect(this@MainActivity, 0xFF141D2B.toInt(), 20, 0x30FFFFFF, 1)
        }
        panel.addView(TextView(this).apply {
            text = getString(R.string.language)
            textSize = 18f
            typeface = Typeface.DEFAULT_BOLD
            setTextColor(Color.WHITE)
        })
        languages.entries.chunked(2).forEach { pair ->
            val row = LinearLayout(this)
            for ((code, name) in pair) {
                val option = TextView(this).apply {
                    text = name
                    textSize = 15f
                    gravity = Gravity.CENTER
                    setTextColor(if (code == language) 0xFFFFBF57.toInt() else Color.WHITE)
                    UiKit.styleControlCard(this@MainActivity, this)
                    setOnClickListener {
                        dialog.dismiss()
                        if (code != language) {
                            prefs.edit().putString("language", code).apply()
                            recreate()
                        }
                    }
                }
                row.addView(option, LinearLayout.LayoutParams(0, dp(46), 1f).apply {
                    setMargins(dp(4), dp(9), dp(4), 0)
                })
                if (code == language) option.requestFocus()
            }
            panel.addView(row, LinearLayout.LayoutParams(MATCH_PARENT, WRAP_CONTENT))
        }
        dialog.setContentView(panel, ViewGroup.LayoutParams(dp(380), WRAP_CONTENT))
        dialog.show()
    }

    private fun updateHud(t: DeviceTelemetry) {
        val temperature = if (t.online && t.tempC > 0) t.tempC.toString() else "—"
        val memory = if (t.online && t.ramAvailMb >= 0) t.ramAvailMb.toString() else "—"
        val status = getString(R.string.device_status, temperature, memory)
        if (status != hudText.text) hudText.text = status
    }

    private fun hiddenSet(): MutableSet<String> =
        prefs.getStringSet("hidden_pkgs", emptySet())?.toMutableSet() ?: mutableSetOf()

    private fun reloadApps(delayMs: Long = 0) {
        dirty = true
        revision++
        sectionsHost.removeCallbacks(refresh)
        if (active) sectionsHost.postDelayed(refresh, delayMs)
    }

    private fun loadApps() {
        val hidden = hiddenSet()
        val includeHidden = showHidden
        val request = revision
        catalog.execute {
            val groups = AppCatalog.load(this, hidden, includeHidden)
            runOnUiThread {
                if (request == revision && active && !isFinishing && !isDestroyed) {
                    dirty = false
                    renderGroups(groups, hidden)
                }
            }
        }
    }

    private fun renderGroups(groups: List<AppGroup>, hidden: Set<String>) {
        val cols = 5
        val gap = dp(16)
        val tileH = dp(92)
        val focusGrid = sectionsHost.childCount == 0 || sectionsHost.hasFocus()
        val focusedBefore = (currentFocus?.tag as? String) ?: lastFocusedPkg

        sectionsHost.removeAllViews()
        var firstTile: View? = null
        var restoreTile: View? = null

        groups.forEachIndexed { gIdx, group ->
            // Section header
            val hdr = LinearLayout(this).apply {
                orientation = LinearLayout.HORIZONTAL
                gravity = Gravity.CENTER_VERTICAL
                isFocusable = false
                setPadding(dp(2), 0, 0, dp(7))
                val dot = View(this@MainActivity).apply {
                    background = GradientDrawable().apply {
                        shape = GradientDrawable.OVAL
                        setColor(group.accentColor)
                    }
                }
                val titleTv = TextView(this@MainActivity).apply {
                    text = group.title
                    textSize = 12f
                    letterSpacing = 0.08f
                    typeface = Typeface.create("sans-serif-medium", Typeface.BOLD)
                    setTextColor(0xFFE3EAF6.toInt())
                }
                val countTv = TextView(this@MainActivity).apply {
                    text = group.apps.size.toString()
                    textSize = 10f
                    typeface = Typeface.create("sans-serif-medium", Typeface.BOLD)
                    setTextColor(0xFF9BA4B8.toInt())
                    setPadding(dp(7), dp(2), dp(7), dp(2))
                    background = UiKit.roundedRect(this@MainActivity, 0xFF283042.toInt(), 99)
                }
                addView(dot, LinearLayout.LayoutParams(dp(7), dp(7)).apply { marginEnd = dp(8) })
                addView(titleTv, LinearLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT).apply { marginEnd = dp(8) })
                addView(countTv, LinearLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT))
            }
            sectionsHost.addView(hdr, LinearLayout.LayoutParams(MATCH_PARENT, WRAP_CONTENT).apply {
                topMargin = if (gIdx == 0) 0 else dp(16)
            })

            // Equal-weight 5-column rows (pixel-perfect left-to-right symmetry)
            group.apps.chunked(cols).forEachIndexed { rIdx, rowApps ->
                val row = LinearLayout(this).apply {
                    orientation = LinearLayout.HORIZONTAL
                    weightSum = cols.toFloat()
                    clipChildren = false
                    clipToPadding = false
                }
                for (c in 0 until cols) {
                    val lp = LinearLayout.LayoutParams(0, tileH, 1f).apply {
                        if (c > 0) marginStart = gap
                    }
                    if (c < rowApps.size) {
                        val app = rowApps[c]
                        val card = makeAppCard(app, app.pkg in hidden)
                        if (firstTile == null) firstTile = card
                        if (app.pkg == focusedBefore) restoreTile = card
                        row.addView(card, lp)
                    } else {
                        row.addView(View(this).apply { isFocusable = false }, lp)
                    }
                }
                sectionsHost.addView(row, LinearLayout.LayoutParams(MATCH_PARENT, WRAP_CONTENT).apply {
                    if (rIdx > 0) topMargin = dp(14)
                })
            }
        }

        val target = restoreTile ?: firstTile
        if (target != null && focusGrid) {
            target.post {
                if (target.isAttachedToWindow) target.requestFocus()
            }
        }
    }

    private fun makeAppCard(app: LaunchApp, isHidden: Boolean): View {
        val restBg = UiKit.cardGradient(this, 0xF0253042.toInt(), 0xF0182232.toInt(), 14, 0x16FFFFFF, 1)
        val litBg = UiKit.cardGradient(this, 0xFF374C65.toInt(), 0xFF24354C.toInt(), 14, 0xFFFFBC56.toInt(), dp(2))

        val iconView = ImageView(this).apply {
            setImageDrawable(app.icon)
            scaleType = ImageView.ScaleType.FIT_CENTER
            alpha = if (isHidden) 0.45f else 1f
        }
        val nameView = TextView(this).apply {
            text = if (isHidden) getString(R.string.hidden_label, app.label) else app.label
            textSize = 13f
            typeface = Typeface.create("sans-serif-medium", Typeface.NORMAL)
            setTextColor(0xFFDCE2EF.toInt())
            gravity = Gravity.CENTER
            maxLines = 1
            ellipsize = TextUtils.TruncateAt.END
            alpha = if (isHidden) 0.5f else 0.94f
            setPadding(dp(6), dp(6), dp(6), 0)
        }

        val card = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER
            tag = app.pkg
            isFocusable = true
            isClickable = true
            background = restBg
            setPadding(dp(10), dp(11), dp(10), dp(8))
            addView(iconView, LinearLayout.LayoutParams(dp(46), dp(46)))
            addView(nameView, LinearLayout.LayoutParams(MATCH_PARENT, WRAP_CONTENT))

            setOnFocusChangeListener { v, focused ->
                v.background = if (focused) litBg else restBg
                v.elevation = if (focused) dp(8).toFloat() else 0f
                v.animate()
                    .scaleX(if (focused) 1.045f else 1f)
                    .scaleY(if (focused) 1.045f else 1f)
                    .setDuration(140)
                    .setInterpolator(UiKit.DECEL)
                    .start()
                iconView.alpha = if (focused) 1f else if (isHidden) 0.45f else 1f
                nameView.alpha = if (focused) 1f else if (isHidden) 0.5f else 0.94f
                if (focused) lastFocusedPkg = app.pkg
            }
            setOnClickListener { launchApp(app) }
            setOnLongClickListener {
                openAppMenu(app, isHidden)
                true
            }
        }
        return card
    }

    private fun launchApp(app: LaunchApp) {
        try {
            val intent = Intent(Intent.ACTION_MAIN).apply {
                component = app.component
                addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            }
            startActivity(intent)
        } catch (_: Exception) {
            runCatching {
                startActivity(requireNotNull(packageManager.getLaunchIntentForPackage(app.pkg)))
            }.onFailure {
                Toast.makeText(this, getString(R.string.failed, app.label), Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun openAppMenu(app: LaunchApp, isHidden: Boolean) {
        val dlg = Dialog(this)
        dlg.requestWindowFeature(Window.FEATURE_NO_TITLE)
        dlg.window?.apply {
            setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT))
            setDimAmount(0.55f)
        }
        val box = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(18), dp(16), dp(18), dp(16))
            background = UiKit.roundedRect(this@MainActivity, 0xF51A1F2B.toInt(), 18, 0x30FFFFFF, 1)
        }
        box.addView(TextView(this).apply {
            text = app.label
            textSize = 15f
            typeface = Typeface.create("sans-serif-medium", Typeface.BOLD)
            setTextColor(0xFFF3F6FC.toInt())
        })
        box.addView(TextView(this).apply {
            text = app.pkg
            textSize = 11f
            setTextColor(0xFF7B859B.toInt())
            setPadding(0, dp(2), 0, dp(12))
        })

        var firstBtn: View? = null
        fun addAction(label: String, isLast: Boolean = false, onClick: () -> Unit) {
            val tv = TextView(this).apply {
                text = label
                textSize = 13.5f
                typeface = Typeface.create("sans-serif-medium", Typeface.NORMAL)
                setTextColor(0xFFF3F6FC.toInt())
                setPadding(dp(14), dp(10), dp(14), dp(10))
                setOnClickListener {
                    dlg.dismiss()
                    onClick()
                }
            }
            UiKit.styleControlCard(this, tv, 11)
            if (firstBtn == null) firstBtn = tv
            box.addView(tv, LinearLayout.LayoutParams(MATCH_PARENT, WRAP_CONTENT).apply {
                if (!isLast) bottomMargin = dp(8)
            })
        }

        addAction(getString(R.string.open_app)) { launchApp(app) }
        addAction(if (isHidden) getString(R.string.show_app) else getString(R.string.hide_app)) {
            val set = hiddenSet()
            if (isHidden) set.remove(app.pkg) else set.add(app.pkg)
            prefs.edit().putStringSet("hidden_pkgs", set).apply()
            reloadApps()
        }
        addAction(getString(R.string.info)) {
            runCatching {
                startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:${app.pkg}")))
            }
        }
        addAction(getString(R.string.uninstall), isLast = true) {
            runCatching {
                startActivity(Intent(Intent.ACTION_DELETE, Uri.parse("package:${app.pkg}")))
            }
        }

        dlg.setContentView(box, ViewGroup.LayoutParams(dp(320), WRAP_CONTENT))
        dlg.show()
        firstBtn?.post { firstBtn?.requestFocus() }
    }
}
