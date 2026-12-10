# Dump MDX files into vocab.db
dumpdict -f path/to/dict1.mdx -f path/to/dict2.mdx

# Dump MDD static files into the Ondict cache directory
dumpdict -f path/to/dict.mdd

# Dump MDX/MDD files in specified directories
dumpdict -d dir1 -d dir2

# Mixed
dumpdict -d dir1 -f path/to/dict.mdx -f path/to/dict.mdd

The SQLite output records the source paths/content hashes, current Ondict configuration,
tokenizer and export limit. Ondict reuses it only when these match the enabled dictionary
configuration at startup; keep the original MDX files available. Build with the same
dictionary order and `-fts-tokenizer` as the application configuration. Rebuilds publish
the new database atomically, leaving an existing output intact if the build fails.
