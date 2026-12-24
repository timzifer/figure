# Architecture decision records

Short records of decisions that were genuinely open, why they went the way they
did, and what would make them worth revisiting.

They exist because `CONCEPT.md` §17 lists open decisions, and a design document
that never records how its own questions were answered stops being trustworthy.
Each record below closes one of those items or pins something the code now
depends on.

| # | Decision | Status | Closes |
|---|---|---|---|
| [0001](0001-module-layout.md) | The gg backend is a nested module in this repository | Accepted | §17.5 |
| [0002](0002-ir-and-backend.md) | The v0.1 IR and `Backend` interface | Accepted | — |
| [0003](0003-text-and-fonts.md) | Text measurement and the font strategy | Accepted | §17.4 |
| [0004](0004-svg-source-of-truth.md) | The built-in emitter is the only SVG path in v0.1 | Accepted | §17.2 |
| [0005](0005-go-version.md) | Go 1.25 is the minimum | Accepted | §17.6 |
| [0006](0006-gg-coupling-surface.md) | How much of gg the adapter is allowed to touch | Accepted | §17.1 |
| [0007](0007-per-mark-colour.md) | Colour varies per mark without changing the IR | Accepted | — |
| [0008](0008-categorical-axes.md) | Categorical axes ride the numeric `Scale` interface | Accepted | — |
| [0009](0009-pdf-backend.md) | PDF is a built-in emitter, not a gg recording | Accepted | — |
| [0010](0010-panel-layout.md) | One constraint solver for every chart shape | Accepted | — |
| [0011](0011-decimation.md) | Decimation at draw time, in device space, by default | Accepted | — |
| [0012](0012-parallel-panels.md) | Panels build in parallel by recording, replayed in order | Accepted | — |
| [0013](0013-arrow-adapter.md) | The Arrow adapter is its own module, and borrows only where it can | Accepted | — |
| [0014](0014-json-spec.md) | The JSON spec is Vega-Lite-shaped, not a Vega-Lite subset | Accepted | §17.3 |
| [0015](0015-hit-testing.md) | Hit-testing indexes what a render emitted, told apart by an observer | Accepted | — |
| [0016](0016-streaming-and-damage.md) | Streaming is a snapshot and a swap; damage is a diff of two recordings | Accepted | — |
| [0017](0017-browser-backend.md) | The browser backend is canvas 2D, in the core, and not gg | Accepted | — |
| [0018](0018-coordinate-systems.md) | Coordinates are a stage between the scales and the IR | Accepted | — |
| [0019](0019-position-adjustments.md) | Stacking is a position adjustment within a layer, derived in `Train` | Accepted | — |
| [0020](0020-discrete-colour-and-multi-entry-legends.md) | Discrete colour is a scale; a layer may contribute many legend entries | Accepted | — |
| [0021](0021-native-window.md) | The native window rasterizes on the CPU and presents one texture | Accepted | — |
| [0022](0022-gpu-tier.md) | The GPU tier is opted into by importing a module | Accepted | — |
| [0023](0023-math-typesetting.md) | Notation is typeset by a pluggable typesetter, installed by wrapping the backend | Accepted | — |
| [0024](0024-accessibility.md) | A chart says what it is in three channels: a name, a description, and its data | Accepted | — |
| [0025](0025-responsive-charts.md) | A chart follows its surface by scaling its theme | Accepted | — |
| [0026](0026-breaking-a-mark-out.md) | A mark is broken out by displacing it, and the coord answers how far | Accepted | — |
| [0027](0027-size-channel-and-the-guide-column.md) | A size channel maps by area, and the guide column is generalised once | Accepted | — |
| [0028](0028-distribution-stats.md) | A distribution stat runs in `Train`, and decides one of its own axes | Accepted | — |
| [0029](0029-extension-model.md) | A third party's geom, scale or coord is a first-class citizen of the spec | Accepted | §17.7 |
| [0030](0030-arrow-major-version.md) | The Arrow adapter's major version is its upstream's, and its import path says so | Accepted | — |
| [0031](0031-tracks.md) | A track is a panel with a fixed extent, on a scale it shares | Accepted | — |
| [0032](0032-text-as-a-mark.md) | Text is a mark that reads a column, and it labels the box a row spans | Accepted | — |
| [0033](0033-smith-charts.md) | A Smith chart is the polar-shaped coord seam, over normalised impedance | Accepted | — |
| [0034](0034-null-values.md) | A null is a missing value, and a column says so beside its values | Accepted | — |
| [0035](0035-label-format-and-locale.md) | A tick label is described rather than computed, and the description carries a language | Accepted | — |
| [0036](0036-error-bars.md) | An interval is a mark, and the encoding says which way it runs | Accepted | — |
| [0037](0037-secondary-axis.md) | A second axis is a scale on the chart and a binding on the layer | Accepted, amended | — |
| [0038](0038-embedded-fonts.md) | A PDF carries the font its labels need, subset to the glyphs it drew | Accepted | — |
| [0039](0039-relational-layouts.md) | A relational layout is a stat in the unit square, and the coord decides what it looks like | Accepted | — |
| [0040](0040-label-collision-avoidance.md) | Participating text layers share a deterministic panel-local label layout | Accepted | — |
| [0041](0041-qq-plots.md) | QQ plots rank the sample before it is drawn | Accepted | — |
| [0042](0042-colour-transforms-and-classes.md) | A colour ramp may compress its domain or cut it into classes | Accepted | — |
| [0043](0043-mark-identity.md) | Mark identity is a column the caller names, resolved outside the geom | Accepted | — |
| [0044](0044-transitions.md) | A transition is a keyed join blended in data space, driven by the host's clock | Accepted | — |
| [0045](0045-linked-views.md) | Linked views are the host's; figure supplies the two ends of the wire | Accepted | — |
| [0046](0046-overlay-layer.md) | The chart owns an overlay, drawn last and announced to nobody | Accepted | — |
| [0047](0047-clickable-legend.md) | A legend answers to a pointer; hiding is the chart's, toggling the caller's | Accepted | — |
| [0048](0048-clickable-colourbar-and-size-key.md) | A colourbar and a size key report a quantity, because neither is a series | Accepted | — |
| [0049](0049-paths-colour-in-classes.md) | A path colours in classes, and the scale decides where the colour changes | Accepted | — |
| [0050](0050-locus-annotations.md) | A locus is an annotation, and the coord draws it | Accepted, amended | — |
| [0051](0051-barycentric-coord.md) | A ternary chart is a barycentric coord, and its third grid family is not furniture | Proposed | — |
| [0052](0052-probability-scales.md) | A probability scale warps the axis, where a QQ plot warps the sample | Accepted, amended | — |
| [0053](0053-tidy-tree-layout.md) | A tidy tree is a bounded deterministic layout, and it is not a force simulation | Accepted, amended | — |
| [0054](0054-statistical-instruments.md) | A domain reduction belongs in `stat` when its output is the chart | Accepted, amended | — |
| [0055](0055-depth-without-a-third-axis.md) | A mark gains volume before a chart gains a dimension | Accepted, amended | — |
| [0056](0056-three-dimensional-charts.md) | A third axis widens the seams that count scales, and the IR stays two-dimensional | Accepted, amended | — |
| [0057](0057-orbiting-a-chart.md) | The camera is a value, and turning it is the host's loop | Accepted, amended | — |
| [0058](0058-what-3d-is-for.md) | What the third dimension is for, and where it stops paying | Planned | — |
| [0059](0059-renaming-and-restarting-the-version.md) | The library is renamed, and the version restarts rather than doubling | Accepted | — |
| [0060](0060-parameter-structs-at-every-seam.md) | Every seam an outsider implements takes a struct, and the count of optional interfaces stops growing | Accepted | — |
| [0061](0061-columns-are-one-value.md) | A column is one value that grows, and identity is its spelling | Accepted | — |
| [0062](0062-a-scene-and-its-views.md) | A scene is the data, a camera is a way of looking at it, and one figure may hold several | Accepted | — |
| [0063](0063-an-overlay-over-a-scene.md) | A scene is painted over too, and the seam is `three`'s own | Accepted | — |
| [0064](0064-a-contour-and-its-lattice.md) | A contour is one tracing, and the lattice under it is one resolver | Accepted | — |
| [0065](0065-horizon-charts.md) | A horizon chart folds its own axis, and the colourbar is the ladder it gives up | Accepted, amended | — |
| [0066](0066-a-raster-mark.md) | A field sampled on a grid is one image, and the lattice already knows its shape | Accepted, amended | — |
| [0067](0067-a-bivariate-colour-channel.md) | A colour channel may carry two readings, and the second one takes resolution away | Accepted, amended | — |
| [0068](0068-gantt-charts.md) | A schedule is a rect with a fraction in it and a second table beside it | Accepted | — |
| [0069](0069-hatching-as-the-third-redundant-channel.md) | A filled mark is told apart by a hatch, drawn rather than declared | Accepted | — |
| [0070](0070-a-third-labelled-family.md) | A coord raises a labelled family of its own, and `Furniture` carries families beside its two sides | Accepted | — |
| [0071](0071-curve-families.md) | A curve is a family chosen for the drawing, and a smoother is a fit chosen for the data | Accepted | — |
| [0072](0072-layered-graph-layout.md) | A layered graph is bounded and deterministic once the sort is stable, and the node's box is decoration rather than layout | Accepted, amended | — |
| [0073](0073-labels-on-a-curve.md) | A label on a curve is placed by the curve, gapped out of it, and seated at the table ADR 0040 set | Accepted | — |
| [0074](0074-sets-are-counted.md) | Sets are counted rather than laid out, and the composition is the caller's | Accepted, amended | — |
| [0075](0075-an-axis-has-a-direction.md) | An axis has a direction, and it belongs to the scale rather than to its domain | Accepted | — |
| [0076](0076-the-other-half-of-the-count.md) | The other half of the count is a mark, and the panel is still the caller's | Accepted | — |
| [0077](0077-a-node-link-layout.md) | A node-link layout is a monotone descent on a named objective | Accepted, amended | — |
| [0078](0078-a-coord-with-more-than-two-axes.md) | A coord may carry more than two axes, and it holds their scales | Accepted | — |
| [0079](0079-parallel-sets.md) | A parallel-sets diagram is a count, and the flow layout already draws it | Accepted | — |
| [0080](0080-nearest-neighbour-cells.md) | A cell is the part of a panel nearest one row, and it is cut where the reader measures it | Accepted | — |
| [0081](0081-a-map-projection.md) | A map projection is a coord that is handed degrees, and its graticule is the two tick lists a panel already has | Accepted | — |
| [0082](0082-a-label-fits-its-box-or-is-called-out.md) | A label fits the shape of its box on screen, is moved, broken or shrunk before it is dropped, and may be called out of it | Accepted | — |
| [0083](0083-an-axis-break-is-marked-or-not-drawn.md) | An axis break belongs to the scale, and it is marked or it is not drawn | Accepted | — |
| [0084](0084-what-v1-promises.md) | v1.0 is tagged when a machine can say the surface did not move, and a point counts as one value | Proposed | — |
| [0085](0085-what-a-market-chart-needs.md) | A market chart is a recipe over marks that exist, and what it lacks is a calendar, a candle and statistics that only look back | Proposed | 0083's business-day deferral, as a catalogue |
| [0086](0086-a-calendar-says-when-time-counts.md) | A calendar says when time counts; the axis takes the rest as folds and starts its weeks where the calendar does | Accepted, amended | 0083's business-day deferral |
| [0087](0087-an-orientation-is-the-encoding-read-a-quarter-turn-round.md) | An orientation is the encoding read a quarter turn round, and a mark turns only where it emits | Accepted | 0053's "bars and boxplots still have none" |
| [0088](0088-a-candle-is-one-mark-that-reads-four-values.md) | A candle is one mark that reads four values and decides its own direction | Accepted, amended | 0085's second rank |
| [0089](0089-a-value-axis-fits-what-its-time-axis-shows.md) | A value axis can fit what the other axis shows, and a stream can revise its last row | Accepted, amended | 0085's third rank |
| [0090](0090-an-axis-describes-the-frame-it-is-drawn-in.md) | An axis describes the frame it is drawn in: a trained range is derived again every render, and a set of names is remembered | Accepted, amended | 0089's open question |
| [0091](0091-a-direction-is-a-colour-channel-any-mark-can-take.md) | A direction is a colour channel any mark can take, read from two columns and painted in the candle's colours | Accepted, amended | 0088's volume-bar revisit |
| [0092](0092-what-a-trading-screen-reads-off-its-edges.md) | A value is tagged on its axis, a crosshair snaps to a row, and an indicator earns a function only where composing it goes wrong | Accepted, amended | 0085's fifth rank |
| [0093](0093-several-symbols-are-a-facet-whose-panels-carry-their-tracks.md) | Several symbols are a facet whose panels carry their own tracks, and a comparison divides each series by its value where the view begins | Proposed | `ErrTrackWithFacet` |
| [0094](0094-the-raster-backend-is-stilus.md) | The raster backend is stilus, and gg is deprecated before v1 freezes it | Accepted | 0021's revisit |
| [0095](0095-every-mark-freezes-and-the-audit-decides-which-ship.md) | Every mark freezes with v1, and the audit decides which ones ship | Accepted | #86 |
| [0096](0096-labels-are-shaped-by-forma.md) | The raster backend's labels are shaped by forma | Accepted | 0094's shaping |

Nothing in §17 is open any more. **§17.7**, the third-party geom and backend
extension API, was the last, and it was held open on purpose until the
milestone that had to answer it: freezing it well is what makes the "last
plotting library" claim survivable. 0018 and 0020 were both shaped by that
deadline — the first widens `geom.Frame` because it had to be widened before
the freeze, the second declines to widen `Geom` because an optional interface
does the same work without spending it — and 0029 is the answer. A decision
that opens after v1.0 gets a record here before it gets code.

## Records not yet implemented

**0051 to 0054 were proposed as a set, and all four have since been built.**
They were
written down because the alternative is worse: each one answers a question
an earlier record left open — 0033's "Revisit if" for the first two, 0039's for
the fourth, 0041's serialisation rule for the third — and a question answered in
a conversation and not in the repository gets answered again, differently, later.

**0050 is the first of the five**, and it is *Accepted, amended*: `geom.Locus` draws a family of curves given by a formula, `stat` names
four of them, and a Nichols diagram and a Smith chart's VSWR circles and
constant-Q arcs are the charts that came with it. Its amendment says where the
implementation sharpened it — chiefly that `Family` is `stat`'s type that `geom`
names, and that a Nichols curve is refined against the panel rather than walked
uniformly round its circle, because the chart is the log-polar view of that
circle and a uniform walk resolves the plunge to −∞ dB or the rest of the curve
and never both.

**0052 is the second**, also *Accepted, amended*: `scale.Probability` warps an
axis by one of four named links, and `examples/weibull` is a life test on
Weibull paper with no mark of its own. Its amendment closes the record's one
open question — the plotting position is `stat.MedianRank` under a scatter,
not an option on the ECDF — and records that the ECDF had been handing a NaN
to the backend at the bottom of its staircase on any axis without a zero,
which a probability axis made impossible to miss.

**0053 is the third**: `geom.Tree` on `stat.Tidy`, with a clustered heatmap
and a radial tree in `examples/dendrogram`. Its amendment records that the
record's one layout is two — the tidy tree for a tree drawn on its depth, one
slot per leaf for a tree drawn on a column of heights — and that a dendrogram
beside a heatmap needs the ordinal breadth axis the record had refused.

**0054 is the fourth**: Kaplan–Meier with `geom.Survival`, the control-chart
limits and Nelson's run rules, the ACF and PACF, ROC and precision–recall, and
the Lorenz curve, with `examples/survival` and `examples/spc`. Its amendment
records that the control limits are a family of functions rather than one, and
that the survival band is the log-log interval for the reason a band below
zero is one nobody can believe.

They are also deliberately written as a set, because four of the five lean on
each other. 0050 introduced the mark 0051 keeps as its escape hatch for a
ternary chart's third grid family and 0053 uses for a funnel plot's contours,
and it is now there to be leant on;
0051 and 0053 both cite 0041's rule that a named member of a closed family
serialises and an arbitrary Go function does not; 0053 narrows a category 0039
refused rather than reopening it. Reading any one of them alone will make it
look more expensive than it is.

A proposed record becomes accepted when it is implemented, or is deleted with a
sentence saying what it got wrong — all five are worked examples of the first,
and 0051 was the last of them: `coord.Ternary` shipped with two of its three
ladders labelled, and **0070** spent the seam the third one was waiting for.

**0055 to 0058 are the same rule applied to 3D**, under the status *Planned*
rather than *Proposed*: the difference is that these four are meant to be built
rather than argued about first, and three of them now have been. **0056 and
0057 are Accepted**: `figure/three` draws a surface, a trajectory and a field of
bars, and turns them at a camera the host holds. Each carries an amendment
saying where the implementation sharpened the record — 0056 on what its single
depth order actually is, 0057 on the three things it left open — because a
record that no longer matches the code is worse than no record. **0055 is
Accepted, amended** too: `coord.Oblique` gives a bar or a rect volume with
`geom.Extrude`, and its amendment says why the depth is a fraction of the
panel rather than a theme length and why an extruded row is reported once per
face. **0058 is Accepted** as well: it was a catalogue rather than a
mechanism, so it waited for the last step of its order of work, and that step
was the Smith sphere — built on the spherical scene that also draws radiation
patterns and the Bloch sphere, which was the test the record set for whether
that scene is a coordinate system. Its order of work is annotated with what landed and with
what the sphere decided. The forms it names without scheduling — a ribbon, a
ternary prism, a spherical histogram — stay unbuilt, and each is a recipe or a
small layer over what now exists.

They exist because 3D had been deferred as one
indivisible thing — `CONCEPT.md` §5 and §14 and
[the v1 audit](../v1-api-audit.md) each defer it in a single line, none of them
saying what "it" is — and that deferral stayed cheap only for as long as nobody
priced the parts. Split, the three have different costs, different blast radii
and different answers: volume is a coord and two geoms, a third axis is a
major version spent on three seams that leaves the IR alone, and turning the
scene is a pure function over a camera. Each earns its keep alone, and each is
the honest prerequisite for the next. 0058 is the fourth and says what the
other three are for: the charts 3D enables, ranked by what the third dimension
gives a reader that the flat chart of the same data does not — the only
ranking under which a 3D bar chart loses to a heatmap and a Smith sphere loses
to nothing. Implementation is a separate step; a Planned record becomes
Accepted when the code that proves it lands.

**0062 is the record 3D turned out to need and none of the four contained.**
0057 made the camera a value so that the host could own the drag; the
consequence nobody had written down is that a value can exist more than once,
so one scene can be looked at from several cameras at once — which is what a
static export, a printed page and an engineering drawing's plan-and-elevations
all need, none of which can be turned. It is a record of its own rather than a
paragraph in 0057 because [ADR 0059](0059-renaming-and-restarting-the-version.md)
asks for one: a change that is not on 0056's list needs a record here before it
needs code.

**0063 is what 0062 left unbuildable.** 0062 closed by saying that highlighting
the row a pointer landed on in every view is the host's, which is right — and a
host had nowhere to draw it, because ADR 0046's overlay stopped at the flat
chart. The record adds the paint and not the state: `three.OverlayView.At` hands
back the pixel the scene drew a value at, in every view, and which rows are
marked is still nobody's business but the program's.

**0064 is the row bucket F carried unbuilt.** ADR 0058 scheduled the contour
between the 3D scatter and the sphere with the argument that one function pays
for two charts, and that argument is the record. What needed writing down is
what *one* function means when two packages draw from it: one tracing, one
lattice resolver, and a saddle rule that is a function of four corner values, so
that a reading taken off the plan and one taken off the surface's floor cannot
disagree.

**0065 to 0067 came out of one sweep rather than out of the code**, which
makes them the first records here written from the outside in: the catalogue at
[xeno.graphics](https://xeno.graphics) was read against `docs/chart-types.md`,
and three of the forms on it turned out to want machinery this library does not
have while the rest turned out to be recipes, options or rows in a record that
already exists. That accounting is in
[chart-types.md](../chart-types.md#the-sweep-of-the-unusual-forms), so that the
ones declined stay declined for a reason rather than being rediscovered.

They are independent of each other and of 0050 to 0054. **0066 was the one with
a dependent**: a raster is what makes a Hovmöller diagram, a spectrogram and a
recurrence plot ordinary rather than impossible, and it is also the backdrop
0064's contours are usually drawn over — so a plan that builds one of them
builds it first, and that is the order the work went in. **0067 is the one that
is a seam rather than a shape**, and it is written as a set of three customers
for that reason: a palette that suppresses a value's resolution, a bin that
says which class it holds, and the bivariate square, none of which would
justify the interface alone. **It is built** too, with all three customers in
`examples/bivariate`; its amendment records that the matrix takes designed
colours rather than blending two ramps — the record contradicted itself there
and kept the refusal — and that the key is drawn from cells the scale describes,
so one drawing function draws a VSUP's tree and a matrix's square.

**0066 is built.** `geom.Raster` draws a field as one image at the panel's own
resolution, `stat.Step` is the question an image asks that a contour does not —
are the cells the same size — and `stat.Lattice.Mean` and `Max` are the two
reductions a lattice finer than the panel needs; `examples/spectrogram` is
1322 frames by 128 bins in one `<image>`. Its amendment records eight things
the record left open, chiefly that the fault messages a raster and a contour
give are now literally one function rather than two that agree, that the axes
are trained to the outer edges of the outer cells because a cell is centred on
its reading, and that a row is reported per cell only while a cell is at least
a pixel across — below that the pixel is a reduction over several cells and no
single row is behind it.

**0070 is the seam three earlier records each declined to spend alone.** 0033
refused Γ as a Smith chart's input and refused the VSWR circles as furniture,
both because a grid family with no tick behind it has nothing to be labelled
by; 0051 drew a ternary chart's third family and could not number it, for the
same reason; 0050 built `geom.Locus`, which is the escape hatch for a family
that is an annotation and deliberately not the answer for one that is furniture.
0033 asked for the three to be reopened together, and this is that: a coord
raises a `coord.Family` carrying its own levels, its own label positions and
its own text, `render` strokes it with the grid and labels it with the ticks
after both axes have had their pick, and `coord.Ternary` reads each component
along its own edge. A projection's graticule and a Smith chart drawn on Γ are
now each a coord's own arithmetic and no further seam.

**0079 is the half of 0078 that a line per row cannot draw.** A
parallel-coordinates plot is the chart for a table of measured quantities, and
the same table with *categorical* columns is a different picture entirely:
nine hundred rows over three categorical columns are nine hundred lines landing
on a dozen paths, which says which combinations occur and nothing about how
many. Both 0078's mark and the sweep in
[chart-types.md](../chart-types.md#the-sweep-of-the-unusual-forms) named the
answer as a flow layout and left it there. The record is what that turns out to
mean: the ribbons are a count (`stat.Crosstab`), the layout under them is
`stat.Sankey`'s unchanged — because the count *is* a flow, and one with the
same total through every column — and the only thing the layout had to learn is
that a category's column is given rather than derived, since the longest path
to a category nothing reaches is zero and would stand it among the sources.

**0080 closes the last row of the sweep that was a decision rather than a
recipe.** The Voronoi verdict in
[chart-types.md](../chart-types.md#the-sweep-of-the-unusual-forms) said the
architectural objection was gone — [ADR 0077](0077-a-node-link-layout.md) had
admitted a bounded layout, and a partition into half-planes descends nothing at
all — and left the form out because *"nobody has asked for the chart, and the
hit-test is a performance question rather than a form."* The second clause is
about a different feature, and the record keeps it: the nearest-site index is
still unwritten and still 0015's business. What the record had to decide is the
question no mark here had faced, and it is the reason this was never a recipe:
**in what space is a distance measured?** A treemap has no coordinates and a
scatter needs no distance; a cell needs both, and there is no length between a
millimetre of rain and a kilometre of easting. So the partition is cut on the
panel, in `Build`, which makes it the fourth stat to run there
([ADR 0028](0028-distribution-stats.md)) and the third mark to compute geometry
in device space — beside a dependency arrow's elbow and a label on a curve, and
for their reason: each is a reading aid rather than a claim about a value. It
is also the first layout-shaped mark whose mark *is* a row, where 0074's bars
and 0079's ribbons are counts and report nothing.

**0081 closes the oldest deferral in the repository, and it did it by
reading the records rather than by building machinery.** A geographic
projection is put off in one line in four places — `CONCEPT.md` §14, the v1
audit, [ADR 0018](0018-coordinate-systems.md)'s "Revisit if" and
[ADR 0080](0080-nearest-neighbour-cells.md)'s "Not in scope" — and argued in
none of them. The two objections on record are that a projection has no linear
interval underneath it and that its graticule has no tick behind it, and both
had already been paid for by charts nobody thought of as maps: 0018 predicted
that a projection *"will want `Frame` to hand a coord the data domain rather
than a mapped position"*, which is exactly what
[ADR 0033](0033-smith-charts.md)'s identity range does, and
[ADR 0070](0070-a-third-labelled-family.md) spent the labelled-family seam with
a projection's graticule named as its third customer. The implementation found
0070 right that the seam was needed and wrong about what for: **once the axes
are degrees the graticule has ticks behind it** — a meridian is what a
longitude tick looks like after the projection has had it — and what has no
tick behind it is the thing none of the four records mentioned, the edge of the
map. A globe's rim is drawn nowhere else. So `coord.Geo` is one file, four
named projections and no change anywhere else in the tree, and the family seam
is spent here on one unlabelled line.

**0065 was the one that fitted the examples already in the repository** — a
machine, a status board and a stream — and it is the one of the three that has
been built. `geom.Horizon` folds a series into bands of equal height and
`stat.Fold` is the arithmetic under it; `examples/horizon` is the wall of
sixteen meters the form exists for. Its amendment records where the
implementation sharpened it, chiefly that the guide is a `scale.Threshold` over
the fold's own boundaries rather than a `Quantize` asked to re-derive them, and
that a row is reported at the band it ends in so that a hit test has one
position per row to index.

**0085 is a catalogue, the second after 0058**, and it is *Proposed* with its
first step built. It answers whether figure can draw a trading screen's chart
— candles on a calendar, volume under the price, the volume at each price
beside it, indicators over it — and the answer is that every part composes
from marks that exist, which `examples/market` draws. What it cannot compose it
ranks: a trading calendar first, which is 0083's deferred business-day axis;
a candle as one mark second; a live chart's price autoscale and replaceable
last row third. It keeps the Stat interface refused, because an indicator is
the case the refusal fits best — numbers in, numbers out, drawn by an ordinary
mark — and it landed the functions that case needs: the trailing windows, an
EMA, a rolling spread, OHLC resampling and a weighted bin, with a downward
triangle for the sell. Each ranked mechanism gets a record of its own.

**0086 and 0087 follow from 0085.** 0086 is the calendar 0085 ranked first,
*Accepted, amended* and built, and it is not a market's: a calendar is an interface that says
which stretches of each day count — a working week of any days, a roster, a
term list, a calendar computed in another calendar system — with a
calendar composed from rules about days the library ships — `Weekdays`,
`Dates`, `EveryNth`, `And`, `Not` — and no holiday tables.
Its closed time becomes folds for an interval the caller names, so the dialect
only gains a week start; the week start becomes the axis's, which until now
was Monday by an accident of Go's zero time; and a day tick that lands in a
fold moves to where time next counts, because with the nights folded every
midnight is inside one. 0087 is 0085's fourth rank, *Accepted*: `geom.Orient`
now lays a bar, a histogram and a boxplot on their side, with the roles of the
columns swapped along with the axes and the turn made once, where each mark
emits.

**0088 is 0085's second rank**, *Accepted, amended* and built: `geom.Candle` reads a position and
the four values through one option, `geom.OHLC`, decides each row's direction
itself, and draws the wick and the body as one mark with one legend — in four
calls whatever the row count. The OHLC bar is a style of it rather than a
mark beside it, direction is drawn twice (colour, and hollow or filled), and
the dialect gains `"candlestick"` with four channels of its own rather than
spending `y` and `y2` on two of the four values.

**0089 is 0085's third rank**, *Accepted, amended* and built: the two halves of a live market
chart. `scale.FitView` makes a value axis fit the rows its panel's pinned X
axis shows, handed to each layer as `Training.Within` in the one training pass
there already is — a layer that cannot restrict its training fits loosely
rather than clipping — and `Live`'s wheel, rubber band and pan leave a fitting
axis alone. `data.Stream.ReplaceLast` is the one revision a stream admits, the
newest row, and `stat.Resampler` is `stat.OHLC` turned inside out for a feed
that arrives a tick at a time.

**0090 is the question 0089 left open**, *Accepted, amended* and built: a trained domain only
widens and render keeps its scales between renders, so a windowed stream's
axes never shrank — its time axis kept the history the window had dropped,
and `examples/stream`'s claim that a full window slides was never true. Every
render now derives a trained range again, once per scale, before its layers
train; a pinned domain is kept, so a zoom survives as before; and a set of
discovered names — a category's slot, a series' colour — is remembered,
because it is identity rather than measurement. `scale.HighWater` is the
opt-in for an axis that should remember its extent.

**0091 answers 0088's *Revisit if***, *Accepted, amended* and built: volume bars coloured by
direction were a hand-computed column again, and impossible on a stream, which
carries numbers only. `geom.DirectionBy(from, to)` is a colour channel any
mark with `ColorBy` takes — a row rises when `to` is at or above `from`, or
above the previous row's `to` — painted in the candle's `Rising` and `Falling`
colours, so a volume track agrees with its candles without being told to, and
the legend's merge by label says rising and falling once.

**0092 is 0085's fifth rank**, *Accepted, amended* and built, and it found that two of its three
items are one mechanism: the last price and a crosshair's readout are both a
value written on an axis, and nothing drew outside a panel but the axes. An
`AxisTag` is furniture a layer (`geom.Tagger`) or an overlay asks for, drawn in
the gutter over the tick labels it covers; `geom.LastValue` is the mark that
asks for one; `Crosshair` snaps to the row nearest the pointer along X through
a new `Index.NearestAlong` and tags its own position. Of the indicators, RSI
and VWAP earn functions — Wilder's smoothing and the session reset are what a
composition gets wrong — and MACD stays a recipe, because composing it is its
definition.

**0093 takes the market chart past one symbol**, *Proposed*. A watchlist is
a facet by symbol whose panels each carry the plot's tracks — repeated, not
spanning, which is why `ErrTrackWithFacet`'s refusal of a spanning band never
applied to it — with a track free where its panel is and a fixed block order
for panel indices. A comparison is `geom.Relative()`: each series divided by
its first value in view, so the zero follows a pan, written by a percent axis
that gains a `+` flag for the sign a comparison is read by.

**0094 replaces the rasterizer**, *Accepted*. A spike drew all 63 gallery
figures through `timzifer/stilus`, with text as opentype outlines filled
through stilus's glyph cache: the pictures match gg's to antialiasing once the
font box comes from the same table, and the renders are 8× faster overall and
15–30× on a typical chart. `backend/gg` is deprecated rather than redirected,
because a redirect would change every caller's pictures under an unchanged
import path, and before v1, so that v1 freezes stilus's API instead of gg's.
`backend/gg` and its GPU tier ship deprecated for five minor releases and are
removed in v0.20.0.

**0095 decides how much of `geom` freezes**, *Accepted*: all of it. Go tags a
module rather than a package, a nested module would rename every specialist
mark in the dialect, and an exclusion list is a promise with a hole in it — so
there is no experimental tier, and what the second audit doubts is removed
before the tag and can return additively. The audit's geom pass starts from the
eighteen marks and forty-two options added since the restart. Discoverability
is documentation: one table of what each mark reads, which `spec`'s tests hold
to the encoder, and a package doc with a matrix of options against marks that a test keeps
current.

**0096 shapes the raster backend's labels**, *Accepted*, with `timzifer/forma`:
kerning, joining scripts and right-to-left text. The Go fonts do not kern, so no
figure moved.
