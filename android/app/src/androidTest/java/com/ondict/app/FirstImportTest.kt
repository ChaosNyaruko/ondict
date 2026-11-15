package com.ondict.app

import android.os.SystemClock
import android.widget.Button
import androidx.test.core.app.ActivityScenario
import androidx.test.espresso.Espresso.onView
import androidx.test.espresso.Espresso.pressBack
import androidx.test.espresso.action.ViewActions.click
import androidx.test.espresso.matcher.ViewMatchers.withId
import androidx.test.espresso.matcher.ViewMatchers.withText
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import mobile.Mobile
import org.json.JSONArray
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/** Run on a clean test installation: the Go dictionary loader is process-scoped. */
@RunWith(AndroidJUnit4::class)
class FirstImportTest {
    @Test
    fun firstImportLoadsAfterReturningFromSetupWithoutRestart() {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val context = instrumentation.targetContext
        assertFalse("This regression requires an unconfigured installation", DictManager.hasConfig(context))

        ActivityScenario.launch(MainActivity::class.java).use { scenario ->
            // Dismissing empty setup must not consume Go's one-time dictionary load.
            onView(withText("Done")).perform(click())
            onView(withId(R.id.nav_import)).perform(click())

            // Exercise the same importer as the file picker, using the real repository MDX.
            instrumentation.context.assets.open("Longman Dictionary of Contemporary English.mdx").use {
                DictManager.importDict(context, "first-import.mdx", it)
            }
            // Back preserves the importer's saved config; Done would save this screen's
            // stale list because this test bypasses the file-picker completion callback.
            pressBack()

            val deadline = SystemClock.uptimeMillis() + 30_000
            var ready = false
            while (!ready && SystemClock.uptimeMillis() < deadline) {
                scenario.onActivity { ready = it.findViewById<Button>(R.id.searchButton).isEnabled }
                if (!ready) SystemClock.sleep(50)
            }
            assertTrue("Search did not become ready after the first import", ready)
            val completions = JSONArray(Mobile.complete("doctor", 10))
            assertTrue("Imported headword must be searchable without a process restart",
                (0 until completions.length()).any { completions.getString(it) == "doctor" })
            assertTrue("Imported definition must be readable",
                Mobile.queryEntry("doctor").contains("trained to treat people who are ill"))
        }
    }
}
