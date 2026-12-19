package dev.cinedeck.os

import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.drawable.Drawable

internal data class LaunchApp(
    val pkg: String,
    val label: String,
    val component: ComponentName,
    val icon: Drawable
)

internal data class AppGroup(
    val title: String,
    val accentColor: Int,
    val apps: List<LaunchApp>
)

internal object AppCatalog {

    private val PROJECTION_PRIORITY = listOf(
        "com.mediatek.wwtv.tvcenter",
        "com.google.android.tv",
        "com.droidlogic.tvinput",
        "com.ntech.localmedia",
        "com.bk.cast",
        "com.airplay.mirror",
        "com.bytefly.dmr",
        "com.cw.bytefly",
        "com.bkdisplay.music",
    )

    private val ENTERTAINMENT_PRIORITY = listOf(
        "org.smarttube.stable",
        "io.gh.reisxd.tizentube.cobalt",
        "com.google.android.youtube.tv",
        "com.netflix.mediaclient",
        "vn.vtv.vtvgotv",
        "com.quang.monstertv",
        "com.bda.moviefinder",
        "org.videolan.vlc",
        "org.xbmc.kodi",
        "com.plexapp.android",
        "com.fptplay.activity",
        "com.vieon.tv",
        "com.viettel.tv360.tv",
    )

    private val EXCLUDED_SYSTEM = setOf(
        "com.android.tv.settings",
        "com.bkdisplay.settings",
    )

    fun load(ctx: Context, hiddenPkgs: Set<String>, includeHidden: Boolean): List<AppGroup> {
        val pm = ctx.packageManager
        val found = linkedMapOf<String, LaunchApp>()

        fun collect(category: String) {
            val intent = Intent(Intent.ACTION_MAIN).addCategory(category)
            val list = pm.queryIntentActivities(intent, PackageManager.MATCH_ALL)
            for (ri in list) {
                val ai = ri.activityInfo ?: continue
                val pkg = ai.packageName ?: continue
                if (pkg == ctx.packageName || !ai.exported || pkg in EXCLUDED_SYSTEM || found.containsKey(pkg)) continue
                if (!includeHidden && pkg in hiddenPkgs) continue
                // PackageManager may cache the label in the system language.
                val label = runCatching {
                    val resId = ri.labelRes.takeIf { it != 0 } ?: ai.labelRes.takeIf { it != 0 }
                        ?: ai.applicationInfo.labelRes
                    if (resId != 0 && ri.nonLocalizedLabel == null && ai.nonLocalizedLabel == null) {
                        ctx.createPackageContext(pkg, 0)
                            .createConfigurationContext(ctx.resources.configuration)
                            .getString(resId)
                    } else ri.loadLabel(pm).toString()
                }.getOrElse { runCatching { ri.loadLabel(pm).toString() }.getOrDefault(pkg) }.trim()
                val icon = runCatching { ri.loadIcon(pm) }.getOrNull()
                    ?: runCatching { pm.getApplicationIcon(pkg) }.getOrNull()
                    ?: continue
                found[pkg] = LaunchApp(
                    pkg = pkg,
                    label = label.ifEmpty { pkg },
                    component = ComponentName(pkg, ai.name),
                    icon = icon
                )
            }
        }

        // Prefer Leanback TV entries first, then regular launcher entries
        collect(Intent.CATEGORY_LEANBACK_LAUNCHER)
        collect(Intent.CATEGORY_LAUNCHER)

        val all = found.values.toList()
        val projection = all.filter { isProjection(it.pkg) }
            .sortedWith(compareBy<LaunchApp> { rank(PROJECTION_PRIORITY, it.pkg) }.thenBy { it.label.lowercase() })
        val entertainment = all.filter { isEntertainment(it.pkg) }
            .sortedWith(compareBy<LaunchApp> { rank(ENTERTAINMENT_PRIORITY, it.pkg) }.thenBy { it.label.lowercase() })
        val utilities = all.filter { !isProjection(it.pkg) && !isEntertainment(it.pkg) }
            .sortedBy { it.label.lowercase() }

        return listOf(
            AppGroup(ctx.getString(R.string.projection), 0xFFF5A524.toInt(), projection),
            AppGroup(ctx.getString(R.string.entertainment), 0xFFEF4444.toInt(), entertainment),
            AppGroup(ctx.getString(R.string.utilities), 0xFF38BDF8.toInt(), utilities),
        ).filter { it.apps.isNotEmpty() }
    }

    private fun isProjection(pkg: String): Boolean {
        if (pkg in PROJECTION_PRIORITY) return true
        val low = pkg.lowercase()
        return low.contains("tvcenter") || low.contains("localmedia") ||
            low.contains("airplay") || low.contains("mirror") ||
            low.contains("bytefly") || low.contains("bk.cast")
    }

    private fun isEntertainment(pkg: String): Boolean {
        if (isProjection(pkg)) return false
        if (pkg in ENTERTAINMENT_PRIORITY) return true
        val low = pkg.lowercase()
        return low.contains("youtube") || low.contains("netflix") || low.contains("vtv") ||
            low.contains("movie") || low.contains("monstertv") || low.contains("plex") ||
            low.contains("kodi") || low.contains("vlc") || low.contains("fptplay") || low.contains("vieon")
    }

    private fun rank(list: List<String>, pkg: String): Int {
        val idx = list.indexOf(pkg)
        return if (idx >= 0) idx else 999
    }
}
