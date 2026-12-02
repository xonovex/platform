# script-moon-diagram-render

`render-diagrams.sh DIRECTORY FORMAT...` renders every Graphviz source of a directory in the Xonovex style of `asset-brand`, in its light mode on a white background, as `svg` or `png`. The `graph-build` task of a project with diagrams runs it.

An export whose render did not change stays untouched. When Git LFS leaves its pointer in the working tree, the script compares with the digest that the pointer names, so the task leaves the working tree clean. The development shell supplies the diagram fonts in `XONOVEX_DIAGRAM_FONTCONFIG_FILE`.
