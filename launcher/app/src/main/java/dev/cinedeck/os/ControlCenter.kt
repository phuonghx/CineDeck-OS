package dev.cinedeck.os

import android.app.Dialog
import android.content.ComponentName
import android.content.Intent
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.ColorDrawable
import android.graphics.drawable.GradientDrawable
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.provider.Settings
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.view.ViewGroup.LayoutParams.MATCH_PARENT
import android.view.ViewGroup.LayoutParams.WRAP_CONTENT
import android.view.Window
import android.view.WindowManager
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import android.widget.Toast
import dev.cinedeck.os.UiKit.dp
import org.json.JSONObject
import java.io.OutputStreamWriter
import java.net.HttpURLConnection
import java.net.URL
import java.util.concurrent.ExecutorService

internal data class DeviceTelemetry(
    val online: Boolean = false,
    val model: String = "",
    val tempC: Int = -1,
    val ramAvailMb: Int = -1,
    val ip: String = "",
    val googleOn: Boolean = false,
    val airplayOn: Boolean = true
)

internal class ControlCenter(
    private val activity: MainActivity,
    private val io: ExecutorService,
    private val onTelemetry: (DeviceTelemetry) -> Unit,
    private val onPackagesChanged: () -> Unit
) {
    private val ui = Handler(Looper.getMainLooper())
    private var running = false
    private var refreshPanel: (() -> Unit)? = null

    @Volatile
    var telemetry = DeviceTelemetry()
        private set

    private val ticker = object : Runnable {
        override fun run() {
            if (!running) return
            pollStats()
            ui.postDelayed(this, 6000L)
        }
    }

    fun start() {
        if (running) return
        running = true
        ui.removeCallbacks(ticker)
        ui.post(ticker)
    }

    fun stop() {
        running = false
        ui.removeCallbacks(ticker)
    }

    fun pollStats(onDone: (() -> Unit)? = null) {
        io.execute {
            val next = try {
                val conn = (URL("http://127.0.0.1:8888/api/stats").openConnection() as HttpURLConnection).apply {
                    connectTimeout = 1500
                    readTimeout = 1500
                    requestMethod = "GET"
                }
                val body = try {
                    conn.inputStream.bufferedReader().use { it.readText() }
                } finally {
                    conn.disconnect()
                }
                val j = JSONObject(body)
                DeviceTelemetry(
                    online = true,
                    model = j.optString("model", ""),
                    tempC = j.optDouble("temp_c", -1.0).toInt(),
                    ramAvailMb = j.optInt("mem_avail_mb", -1),
                    ip = j.optString("ip", ""),
                    googleOn = j.optBoolean("google_enabled", false),
                    airplayOn = j.optBoolean("airplay_enabled", true)
                )
            } catch (_: Exception) {
                telemetry.copy(online = false)
            }
            telemetry = next
            ui.post {
                if (activity.isDestroyed || activity.isFinishing) return@post
                onTelemetry(next)
                refreshPanel?.invoke()
                onDone?.invoke()
            }
        }
    }

    fun open() {
        val ctx = activity
        val dlg = Dialog(ctx)
        dlg.requestWindowFeature(Window.FEATURE_NO_TITLE)
        dlg.window?.apply {
            setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT))
            setDimAmount(0.55f)
            setGravity(Gravity.END or Gravity.CENTER_VERTICAL)
            attributes = attributes.apply {
                x = ctx.dp(22)
                y = 0
                width = ctx.dp(412)
                height = WindowManager.LayoutParams.WRAP_CONTENT
            }
        }

        val rootCard = LinearLayout(ctx).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(ctx.dp(20), ctx.dp(18), ctx.dp(20), ctx.dp(16))
            clipChildren = false
            clipToPadding = false
            background = GradientDrawable(
                GradientDrawable.Orientation.TOP_BOTTOM,
                intArrayOf(0xF51A1F2B.toInt(), 0xF5121620.toInt())
            ).apply {
                cornerRadius = ctx.dp(22).toFloat()
                setStroke(ctx.dp(1), 0x2EFFFFFF)
            }
        }

        // Header
        val hdr = LinearLayout(ctx).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
        }
        val titleCol = LinearLayout(ctx).apply { orientation = LinearLayout.VERTICAL }
        titleCol.addView(TextView(ctx).apply {
            text = ctx.applicationInfo.loadLabel(ctx.packageManager)
            textSize = 15f
            letterSpacing = 0.04f
            typeface = Typeface.create("sans-serif-medium", Typeface.BOLD)
            setTextColor(0xFFF3F6FC.toInt())
        })
        val hwName = telemetry.model.ifBlank { Build.MODEL ?: "Android TV" }
        titleCol.addView(TextView(ctx).apply {
            text = if (telemetry.ip.isNotEmpty()) "$hwName • ${telemetry.ip}" else hwName
            textSize = 11f
            setTextColor(0xFF7B859B.toInt())
        })
        hdr.addView(titleCol, LinearLayout.LayoutParams(0, WRAP_CONTENT, 1f))

        fun statChip(textStr: String, ringColor: Int): TextView = TextView(ctx).apply {
            text = textStr
            textSize = 11f
            typeface = Typeface.create("sans-serif-medium", Typeface.BOLD)
            setTextColor(0xFFE5EAF5.toInt())
            setPadding(ctx.dp(9), ctx.dp(4), ctx.dp(9), ctx.dp(4))
            background = UiKit.roundedRect(ctx, 0xFF232938.toInt(), 99, (ringColor and 0x00FFFFFF) or 0x55000000, 1)
        }

        val tempChip = statChip(if (telemetry.tempC > 0) "${telemetry.tempC}°C" else "--°C", 0xFFF5A524.toInt())
        val ramChip = statChip(if (telemetry.ramAvailMb > 0) "${telemetry.ramAvailMb}MB" else "--MB", 0xFF22C55E.toInt())
        hdr.addView(tempChip, LinearLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT).apply { marginEnd = ctx.dp(6) })
        hdr.addView(ramChip, LinearLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT))
        rootCard.addView(hdr)

        rootCard.addView(View(ctx).apply { setBackgroundColor(0x16FFFFFF) },
            LinearLayout.LayoutParams(MATCH_PARENT, ctx.dp(1)).apply { topMargin = ctx.dp(12) })

        fun sectionHeader(title: String) = TextView(ctx).apply {
            text = title
            textSize = 10.5f
            letterSpacing = 0.08f
            typeface = Typeface.create("sans-serif-medium", Typeface.BOLD)
            setTextColor(0xFF7B859B.toInt())
            setPadding(ctx.dp(2), ctx.dp(10), 0, ctx.dp(6))
        }

        // Section 1: Input Sources
        rootCard.addView(sectionHeader(activity.getString(R.string.inputs)))
        val srcRow = LinearLayout(ctx).apply {
            orientation = LinearLayout.HORIZONTAL
            clipChildren = false
            clipToPadding = false
        }

        fun addSourceTile(iconRes: Int, labelText: String, accent: Int, isLast: Boolean, onClick: () -> Unit): View {
            val tile = LinearLayout(ctx).apply {
                orientation = LinearLayout.HORIZONTAL
                gravity = Gravity.CENTER
                setPadding(ctx.dp(8), ctx.dp(10), ctx.dp(8), ctx.dp(10))
                val iv = ImageView(ctx).apply {
                    setImageResource(iconRes)
                    setColorFilter(accent)
                    scaleType = ImageView.ScaleType.FIT_CENTER
                }
                val tv = TextView(ctx).apply {
                    text = labelText
                    textSize = 12.5f
                    typeface = Typeface.create("sans-serif-medium", Typeface.BOLD)
                    setTextColor(0xFFF3F6FC.toInt())
                }
                addView(iv, LinearLayout.LayoutParams(ctx.dp(16), ctx.dp(16)).apply { marginEnd = ctx.dp(6) })
                addView(tv, LinearLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT))
                setOnClickListener {
                    dlg.dismiss()
                    onClick()
                }
            }
            UiKit.styleControlCard(ctx, tile, 12)
            srcRow.addView(tile, LinearLayout.LayoutParams(0, ctx.dp(44), 1f).apply {
                if (!isLast) marginEnd = ctx.dp(8)
            })
            return tile
        }

        val firstFocus = addSourceTile(R.drawable.ic_cinedeck_hdmi, "HDMI 1", 0xFF38BDF8.toInt(), false) {
            callRemote("GET", "/api/key?k=hdmi1", null, activity.getString(R.string.hdmi1))
        }
        addSourceTile(R.drawable.ic_cinedeck_hdmi, "HDMI 2", 0xFF818CF8.toInt(), false) {
            callRemote("GET", "/api/key?k=hdmi2", null, activity.getString(R.string.hdmi2))
        }
        addSourceTile(R.drawable.ic_cinedeck_tv, "AV / TV", 0xFF34D399.toInt(), true) {
            launchComponent("com.mediatek.wwtv.tvcenter", "com.mediatek.wwtv.tvcenter.nav.TurnkeyUiMainActivity")
        }
        rootCard.addView(srcRow)

        // Section 2: 2x2 Control Grid
        rootCard.addView(sectionHeader(activity.getString(R.string.controls)))
        var ramTileSub: TextView? = null

        fun makeGridTile(
            iconRes: Int,
            accent: Int,
            title: String,
            subtitle: String,
            isRight: Boolean,
            closeOnClick: Boolean,
            onClick: () -> Unit
        ): LinearLayout {
            val tile = LinearLayout(ctx).apply {
                orientation = LinearLayout.HORIZONTAL
                gravity = Gravity.CENTER_VERTICAL
                setPadding(ctx.dp(11), ctx.dp(10), ctx.dp(10), ctx.dp(10))
                addView(UiKit.makeIconBadge(ctx, iconRes, accent, 34, 18))
                val col = LinearLayout(ctx).apply {
                    orientation = LinearLayout.VERTICAL
                    setPadding(ctx.dp(10), 0, 0, 0)
                }
                col.addView(TextView(ctx).apply {
                    text = title
                    textSize = 12.5f
                    typeface = Typeface.create("sans-serif-medium", Typeface.BOLD)
                    setTextColor(0xFFF3F6FC.toInt())
                    setSingleLine(true)
                    ellipsize = android.text.TextUtils.TruncateAt.END
                })
                val stv = TextView(ctx).apply {
                    text = subtitle
                    textSize = 10.5f
                    setTextColor(0xFF8B95AB.toInt())
                    setSingleLine(true)
                    ellipsize = android.text.TextUtils.TruncateAt.END
                }
                if (iconRes == R.drawable.ic_cinedeck_bolt) ramTileSub = stv
                col.addView(stv)
                addView(col, LinearLayout.LayoutParams(0, WRAP_CONTENT, 1f))
                setOnClickListener {
                    if (closeOnClick) dlg.dismiss()
                    onClick()
                }
            }
            UiKit.styleControlCard(ctx, tile, 14)
            tile.layoutParams = LinearLayout.LayoutParams(0, ctx.dp(60), 1f).apply {
                if (!isRight) marginEnd = ctx.dp(8)
            }
            return tile
        }

        val gridRow1 = LinearLayout(ctx).apply {
            orientation = LinearLayout.HORIZONTAL
            clipChildren = false
            clipToPadding = false
        }
        gridRow1.addView(makeGridTile(R.drawable.ic_cinedeck_projector, 0xFFF5A524.toInt(), activity.getString(R.string.picture), activity.getString(R.string.display), false, true) {
            launchDisplaySettings()
        })
        gridRow1.addView(makeGridTile(R.drawable.ic_cinedeck_speaker, 0xFF38BDF8.toInt(), activity.getString(R.string.speaker), activity.getString(R.string.screen_off), true, true) {
            callRemote("GET", "/api/key?k=bt_speaker", null, activity.getString(R.string.speaker_start))
        })
        rootCard.addView(gridRow1, LinearLayout.LayoutParams(MATCH_PARENT, WRAP_CONTENT).apply { bottomMargin = ctx.dp(8) })

        val gridRow2 = LinearLayout(ctx).apply {
            orientation = LinearLayout.HORIZONTAL
            clipChildren = false
            clipToPadding = false
        }
        gridRow2.addView(makeGridTile(R.drawable.ic_cinedeck_bolt, 0xFF22C55E.toInt(), activity.getString(R.string.boost),
            if (telemetry.ramAvailMb > 0) activity.getString(R.string.available, telemetry.ramAvailMb) else activity.getString(R.string.optimize), false, false) {
            callRemote("POST", "/api/boost", "{}", activity.getString(R.string.boosted)) {
                ramChip.text = if (telemetry.ramAvailMb > 0) "${telemetry.ramAvailMb}MB" else "--MB"
                ramTileSub?.text = if (telemetry.ramAvailMb > 0) activity.getString(R.string.available, telemetry.ramAvailMb) else activity.getString(R.string.done)
            }
        })
        gridRow2.addView(makeGridTile(R.drawable.ic_cinedeck_gear, 0xFF94A3B8.toInt(), "Android TV", activity.getString(R.string.system_settings), true, true) {
            runCatching { ctx.startActivity(Intent(Settings.ACTION_SETTINGS)) }
        })
        rootCard.addView(gridRow2)

        // Section 3: Background Service Toggles
        rootCard.addView(sectionHeader(activity.getString(R.string.services)))

        val refreshToggles = mutableListOf<() -> Unit>()
        fun makeToggleCard(
            iconRes: Int,
            accent: Int,
            title: String,
            descOn: String,
            descOff: String,
            getState: () -> Boolean,
            onToggle: (Boolean, () -> Unit) -> Unit,
            bottomGap: Int
        ) {
            val subTv = TextView(ctx).apply {
                textSize = 10.5f
                setTextColor(0xFF8B95AB.toInt())
                setSingleLine(true)
                ellipsize = android.text.TextUtils.TruncateAt.END
            }
            val badgeTv = TextView(ctx).apply {
                textSize = 11f
                typeface = Typeface.create("sans-serif-medium", Typeface.BOLD)
                gravity = Gravity.CENTER
                setPadding(ctx.dp(12), ctx.dp(5), ctx.dp(12), ctx.dp(5))
            }
            fun syncVisual() {
                if (!telemetry.online) {
                    subTv.text = ctx.getString(R.string.offline)
                    badgeTv.text = "—"
                    return
                }
                val on = getState()
                subTv.text = if (on) descOn else descOff
                badgeTv.text = if (on) activity.getString(R.string.enabled) else activity.getString(R.string.disabled)
                badgeTv.setTextColor(if (on) 0xFF06150B.toInt() else 0xFF9BA4B8.toInt())
                badgeTv.background = UiKit.roundedRect(ctx, if (on) 0xFF22C55E.toInt() else 0xFF2F374A.toInt(), 99)
            }
            syncVisual()

            val row = LinearLayout(ctx).apply {
                orientation = LinearLayout.HORIZONTAL
                gravity = Gravity.CENTER_VERTICAL
                setPadding(ctx.dp(11), ctx.dp(9), ctx.dp(12), ctx.dp(9))
                addView(UiKit.makeIconBadge(ctx, iconRes, accent, 32, 17))
                val col = LinearLayout(ctx).apply {
                    orientation = LinearLayout.VERTICAL
                    setPadding(ctx.dp(10), 0, ctx.dp(8), 0)
                }
                col.addView(TextView(ctx).apply {
                    text = title
                    textSize = 13f
                    typeface = Typeface.create("sans-serif-medium", Typeface.BOLD)
                    setTextColor(0xFFF3F6FC.toInt())
                    setSingleLine(true)
                    ellipsize = android.text.TextUtils.TruncateAt.END
                })
                col.addView(subTv)
                addView(col, LinearLayout.LayoutParams(0, WRAP_CONTENT, 1f))
                addView(badgeTv, LinearLayout.LayoutParams(ctx.dp(56), WRAP_CONTENT))
                setOnClickListener {
                    if (!telemetry.online) {
                        Toast.makeText(ctx, ctx.getString(R.string.offline), Toast.LENGTH_SHORT).show()
                        pollStats { syncVisual() }
                        return@setOnClickListener
                    }
                    isClickable = false
                    val target = !getState()
                    badgeTv.text = "..."
                    onToggle(target) {
                        isClickable = true
                        syncVisual()
                        ramChip.text = if (telemetry.ramAvailMb > 0) "${telemetry.ramAvailMb}MB" else "--MB"
                        ramTileSub?.text = if (telemetry.ramAvailMb > 0) activity.getString(R.string.available, telemetry.ramAvailMb) else activity.getString(R.string.optimize)
                        onPackagesChanged()
                    }
                }
            }
            refreshToggles.add { if (row.isClickable) syncVisual() }
            UiKit.styleControlCard(ctx, row, 14)
            rootCard.addView(row, LinearLayout.LayoutParams(MATCH_PARENT, ctx.dp(54)).apply {
                bottomMargin = ctx.dp(bottomGap)
            })
        }

        makeToggleCard(
            iconRes = R.drawable.ic_cinedeck_apps,
            accent = 0xFF60A5FA.toInt(),
            title = activity.getString(R.string.google),
            descOn = activity.getString(R.string.google_active),
            descOff = activity.getString(R.string.google_inactive),
            getState = { telemetry.googleOn },
            onToggle = { next, done ->
                callRemote("POST", "/api/google", """{"enabled":$next}""",
                    if (next) activity.getString(R.string.google_on) else activity.getString(R.string.google_off), done)
            },
            bottomGap = 8
        )

        makeToggleCard(
            iconRes = R.drawable.ic_cinedeck_cast,
            accent = 0xFFF472B6.toInt(),
            title = "AirPlay & Cast",
            descOn = activity.getString(R.string.cast_active),
            descOff = activity.getString(R.string.cast_inactive),
            getState = { telemetry.airplayOn },
            onToggle = { next, done ->
                callRemote("POST", "/api/airplay", """{"enabled":$next}""",
                    if (next) activity.getString(R.string.cast_on) else activity.getString(R.string.cast_off), done)
            },
            bottomGap = 12
        )

        // Footer
        val footer = LinearLayout(ctx).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(ctx.dp(10), ctx.dp(7), ctx.dp(10), ctx.dp(7))
            background = UiKit.roundedRect(ctx, 0xFF10131C.toInt(), 10, 0x14FFFFFF, 1)
            val iv = ImageView(ctx).apply {
                setImageResource(R.drawable.ic_cinedeck_remote)
                setColorFilter(0xFFF5A524.toInt())
            }
            val ipHint = if (telemetry.ip.isNotEmpty()) "http://${telemetry.ip}:8888  •  " else ""
            val tv = TextView(ctx).apply {
                text = ctx.getString(R.string.remote_hint, ipHint)
                textSize = 10.5f
                setTextColor(0xFF8B95AB.toInt())
                setSingleLine(true)
                ellipsize = android.text.TextUtils.TruncateAt.END
            }
            addView(iv, LinearLayout.LayoutParams(ctx.dp(14), ctx.dp(14)).apply { marginEnd = ctx.dp(8) })
            addView(tv, LinearLayout.LayoutParams(0, WRAP_CONTENT, 1f))
        }
        rootCard.addView(footer)

        dlg.setContentView(rootCard, ViewGroup.LayoutParams(ctx.dp(412), WRAP_CONTENT))
        refreshPanel = {
            tempChip.text = if (telemetry.online && telemetry.tempC > 0) "${telemetry.tempC}°C" else "--°C"
            ramChip.text = if (telemetry.online && telemetry.ramAvailMb >= 0) "${telemetry.ramAvailMb}MB" else "--MB"
            ramTileSub?.text = if (telemetry.online && telemetry.ramAvailMb >= 0)
                ctx.getString(R.string.available, telemetry.ramAvailMb) else ctx.getString(R.string.optimize)
            refreshToggles.forEach { it() }
        }
        dlg.setOnDismissListener { refreshPanel = null }
        dlg.show()
        firstFocus.post { firstFocus.requestFocus() }
    }

    private fun launchDisplaySettings() {
        try {
            activity.startActivity(
                Intent(Intent.ACTION_MAIN).setComponent(
                    ComponentName("com.bkdisplay.settings", "com.bkdisplay.settings.ui.MainPage")
                )
            )
        } catch (_: Exception) {
            runCatching { activity.startActivity(Intent(Settings.ACTION_DISPLAY_SETTINGS)) }
                .onFailure { runCatching { activity.startActivity(Intent(Settings.ACTION_SETTINGS)) } }
        }
    }

    private fun launchComponent(pkg: String, cls: String) {
        try {
            activity.startActivity(Intent(Intent.ACTION_MAIN).setComponent(ComponentName(pkg, cls)))
        } catch (_: Exception) {
            runCatching {
                activity.packageManager.getLaunchIntentForPackage(pkg)?.let { activity.startActivity(it) }
            }.onFailure {
                Toast.makeText(activity, activity.getString(R.string.failed, pkg), Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun callRemote(
        method: String,
        path: String,
        jsonBody: String?,
        okMsg: String,
        onUpdated: (() -> Unit)? = null
    ) {
        io.execute {
            var msg = okMsg
            try {
                val conn = (URL("http://127.0.0.1:8888$path").openConnection() as HttpURLConnection).apply {
                    connectTimeout = 2500
                    readTimeout = 8000
                    requestMethod = method
                    if (jsonBody != null) {
                        doOutput = true
                        setRequestProperty("Content-Type", "application/json")
                        OutputStreamWriter(outputStream).use { it.write(jsonBody) }
                    }
                }
                val body = try {
                    conn.inputStream.bufferedReader().use { it.readText() }
                } finally {
                    conn.disconnect()
                }
                val j = JSONObject(body)
                var cur = telemetry
                if (j.has("google_enabled")) cur = cur.copy(googleOn = j.optBoolean("google_enabled", cur.googleOn))
                if (j.has("airplay_enabled")) cur = cur.copy(airplayOn = j.optBoolean("airplay_enabled", cur.airplayOn))
                if (j.has("mem_avail_mb")) {
                    val m = j.optInt("mem_avail_mb", -1)
                    if (m > 0) {
                        cur = cur.copy(ramAvailMb = m)
                        msg = "$okMsg (${activity.getString(R.string.available, m)})"
                    }
                }
                telemetry = cur
            } catch (_: Exception) {
                msg = activity.getString(R.string.offline)
            }
            ui.post {
                if (activity.isDestroyed || activity.isFinishing) return@post
                Toast.makeText(activity, msg, Toast.LENGTH_SHORT).show()
                onTelemetry(telemetry)
                pollStats(onUpdated)
            }
        }
    }
}
