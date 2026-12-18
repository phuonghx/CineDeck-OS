package dev.cinedeck.os

import android.content.Context
import android.graphics.drawable.GradientDrawable
import android.view.Gravity
import android.view.View
import android.view.animation.DecelerateInterpolator
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout

internal object UiKit {
    val DECEL = DecelerateInterpolator()

    fun Context.dp(v: Int): Int = (v * resources.displayMetrics.density + 0.5f).toInt()

    fun cinemaBackground(): GradientDrawable = GradientDrawable(
        GradientDrawable.Orientation.TL_BR,
        intArrayOf(0xFF1E354B.toInt(), 0xFF101C2B.toInt(), 0xFF090F19.toInt())
    ).apply { setDither(true) }

    fun roundedRect(
        ctx: Context,
        fill: Int,
        radiusDp: Int,
        strokeColor: Int = 0,
        strokeDp: Int = 0
    ): GradientDrawable = GradientDrawable().apply {
        shape = GradientDrawable.RECTANGLE
        cornerRadius = ctx.dp(radiusDp).toFloat()
        setColor(fill)
        if (strokeDp > 0 && strokeColor != 0) setStroke(ctx.dp(strokeDp), strokeColor)
    }

    fun cardGradient(
        ctx: Context,
        topColor: Int,
        bottomColor: Int,
        radiusDp: Int,
        strokeColor: Int,
        strokePx: Int
    ): GradientDrawable = GradientDrawable(
        GradientDrawable.Orientation.TOP_BOTTOM,
        intArrayOf(topColor, bottomColor)
    ).apply {
        cornerRadius = ctx.dp(radiusDp).toFloat()
        setStroke(strokePx, strokeColor)
        setDither(true)
    }

    fun makeIconBadge(
        ctx: Context,
        drawableRes: Int,
        accentColor: Int,
        sizeDp: Int = 34,
        iconDp: Int = 18
    ): FrameLayout {
        val fill = (accentColor and 0x00FFFFFF) or 0x26000000
        val ring = (accentColor and 0x00FFFFFF) or 0x45000000
        return FrameLayout(ctx).apply {
            background = roundedRect(ctx, fill, 10, ring, 1)
            val iv = ImageView(ctx).apply {
                setImageResource(drawableRes)
                setColorFilter(accentColor)
                scaleType = ImageView.ScaleType.FIT_CENTER
            }
            addView(iv, FrameLayout.LayoutParams(ctx.dp(iconDp), ctx.dp(iconDp), Gravity.CENTER))
            layoutParams = LinearLayout.LayoutParams(ctx.dp(sizeDp), ctx.dp(sizeDp))
        }
    }

    fun styleControlCard(ctx: Context, v: View, radiusDp: Int = 14) {
        val normalBg = roundedRect(ctx, 0xFF222836.toInt(), radiusDp, 0x1AFFFFFF, 1)
        val focusBg = roundedRect(ctx, 0xFF2F374A.toInt(), radiusDp, 0xFFF5A524.toInt(), 2)
        v.background = normalBg
        v.isFocusable = true
        v.isClickable = true
        v.setOnFocusChangeListener { view, focused ->
            view.background = if (focused) focusBg else normalBg
            view.animate()
                .scaleX(if (focused) 1.03f else 1f)
                .scaleY(if (focused) 1.03f else 1f)
                .setDuration(120)
                .setInterpolator(DECEL)
                .start()
        }
    }
}
