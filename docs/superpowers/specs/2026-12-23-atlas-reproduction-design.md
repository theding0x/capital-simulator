# Atlas: reproduction year by year (step 6)

Status: approved by Aaron on 2026-12-24 as written, and built in the same pull request (#648). The section "As built" lists where the code differs from the text.
Plan: <https://claude.ai/artifact/PeueYGEeEMMbafxLWaQB3F>
Follows: `2026-12-23-atlas-rent-and-return-design.md` (step 5, merged as #647)
Issues: #641 (its turnover half was settled by step 3), part of #638 and, in the panel of Vol. II Ch. 21, #604, #605, #606, #607, #620
Vault: Vol. II Ch. 20–21; Vol. III Ch. 10 and 15

## What changes for the reader

The Atlas shows two departments that always fit together, because one is calculated from the other.
Every product finds its buyer. The run itself contradicts this. I added up what the capitals
buy each year and compared it with what they make:

- In the first two years they buy 12% less than they make, because they put money aside for new plant.
- In year 15, after the first crisis, all the plant scrapped is replaced at once, and they would buy a third more than is made.

So the contradiction is already in the economy, and the Atlas hides it. Each capital acts reasonably when it sells and
keeps the money. But what one capital keeps back, another fails to sell. Some capitals "sell without buying; the others are on the point
of actual expansion of reproduction, and buy without selling" (Vol. II Ch. 21). Reproduction succeeds only if
the two sides happen to match, and nobody sees to it that they do.

Step 6 lets the two departments be what the trades make them. They can then fall out of proportion, and the reader can watch
how capital restores the proportion: by moving between trades, or by a crash.

- Every trade belongs to a department, and the departments buy from each other every year.
- Goods can remain unsold, and means of production can run short. Both act on the run.
- New capital moves to where goods are wanted. The trades therefore grow unevenly.
- One exhibit is rebuilt and two are new. There is no new lever: the mobility of capital gets a second meaning.
- The five errors in the panel of Ch. 21 are repaired.

## Calls open to correction

1. **Reproduction acts on the run.** Total capital at year 60 is £315,000 instead of £394,000, and £3.9m instead of £5.5m at year 200.
   The crises stay at years 14, 24 … 104. If you would rather only see the disproportion and leave the run as it is, that is
   the second approach below.
2. **Each trade belongs wholly to one department.** Department II is bakery, brewery, pottery, matches and calico printing. The other
   nine make means of production. That includes farming, whose grain goes to the brewery and bakery, and the textile mill, whose
   cloth goes to the calico printer. Marx allows for goods that serve both ends: means of production are commodities that "must, or at least may, pass
   into productive consumption" (Ch. 20). The seeded sizes leave little choice. At the opening
   consumers buy 17% of the product, and these five trades make 18%.
3. **The mobility lever also moves new capital.** Until now it only equalised the rates of profit. For Marx both are one
   movement: "capital withdraws from a sphere with a low rate of profit and invades others" (Vol. III Ch. 10). In the model capital follows
   sales, not market prices, because the Atlas has only prices of production.
4. **The amount of money does not grow.** This is an assumption of the model. Marx also rejects the idea that the hoards of all capitalists come from newly
   mined gold. Hoards use money that already circulates, and they are possible as long as sales without purchase are matched by purchases without
   sale (Ch. 21). The Atlas shows the case where they are not matched: every pound put aside beyond the opening sum is a pound of goods somebody has not
   sold. In the trial this holds to within a few pence a year, except in a crash. I think it is the most instructive result of the step.
5. **A crisis now needs real growth.** Today a rise in the capital advanced by a single penny is enough for the test of absolute over-production.
   I would ask for 1%. The default run does not change. Without this, the accumulation lever at 0% leads to a
   crisis every few years, which contradicts the idea of simple reproduction.

## Approaches

| Approach | Consequence |
|---|---|
| Correct the drawing only: sort the trades into departments and compare with what is required | The disproportion becomes visible, but goods that nobody buys count as sold. #638 stays open |
| Show each year's sales and unsold goods without effect on the run | Honest about the contradiction, but nothing follows from it. Without correction, unsold consumption goods grow to more than 40 years' product by year 200 |
| **Let unsold and missing goods act on the run** | Reproduction can succeed or fail. The run and its figures change |
| A table of what each trade buys from each other trade | Closest to a real economy, but it needs about 200 assumed figures that *Capital* does not give |

I recommend the third.

## The model

### A year of exchange

Both sums are at prices of production, since these are the prices at which the Atlas sells.

| Department | Offered | Bought |
|---|---|---|
| I, means of production | The year's product of its nine trades + unsold stock | Materials used up, plant renewed, and the constant part of new capital |
| II, means of consumption | The year's product of its five trades + unsold stock | Wages, including those of newly hired workers, and what capitalists and landlords consume |

- **Too little is bought.** The rest stays in stock for the next year.
  The seller is still credited with the full price, as today: credit carries it until the goods sell or are written off. So unsold goods
  act on the run through where capital moves, through what is written off, and through the crash, but not through the seller's own profit.
- **Means of production run short.** Materials for current production come first. Renewal and expansion get what is left, all capitals in the same
  proportion. Plant that cannot be replaced runs on without transferring value, as scrapped plant already does since step 3. The money returns to the hoards.
- **Means of consumption run short.** Capitalists cannot consume what does not exist. They accumulate that sum instead. The shortfall includes the wages of new
  workers, so it is calculated again until nothing is missing. Marx has a similar case, in which workers of I consume the goods and the capitalists of
  II "are compelled to capitalise these 110s which they cannot consume" (Ch. 21). By default this never happens.

### Where new capital goes

1. Take what each department sold on average in the last ten years, and subtract a tenth of its unsold stock.
2. This gives the share σ in which I should produce. A negative result for a department counts as zero.
3. It is turned into capital. With p₁ and p₂ as product per pound of capital, and K as all capital with this year's accumulated profit A, Department I should
   have K₁* = σ·p₂·K ÷ (σ·p₂ + (1 − σ)·p₁). It receives K₁* − K₁, at least nothing and at most A. II receives the rest. Within a department the sum is
   divided by capital advanced.
4. The mobility lever sets how much of this happens. In between, the two results are mixed. At 0% each department keeps its own profit.

At the opening, before any sales are known, the proportion is the one the Atlas calculates today.

### The crash in one department

Marx considers the case that IIc grows larger than I(v + s). This over-production in II "could not be adjusted in any other way than by a
great crash, in consequence of which some capital of II would get transferred to I" (Ch. 21). The
trigger, the sizes and the application to Department I as well are the model's own:

- It breaks out when a department's unsold goods from the years before exceed a whole year of its present product, at most every second year.
- The department closes as many of its works as exceed the proportion (K* above, without A). The value of closed plant not yet recovered is lost.
- What is set free goes to the hoards of the other department: the wages advanced, the wear fund, the closed works' part of the hoards, and the value of their materials.
  The materials themselves return to the market as unsold means of production, so that no value appears from nowhere.
- A quarter of the department's unsold goods is written off.

A general crisis (step 3) also writes off a quarter of all unsold goods, because part of the commodities can be
sold "only through an immense contraction of their prices" (Vol. III Ch. 15). The loss falls on the hoards, those of the department first, then all others as its creditors. It
cannot exceed the hoards. From year 34 on they are usually too small for the full quarter, and later II has none left in a crisis, so that I bears its loss.

## The trial calculation

A copy of the present model with these rules, default levers:

| Year | Department I's share of the product | Its goods bought, wanted ÷ made | Unsold in I | Unsold in II | Total capital |
|---|---|---|---|---|---|
| 0 | 81.5% | 87% | £9,500 | £1,700 | £56,400 |
| 2 | 81.4% | 114% | £8,900 | £3,100 | £58,700 |
| 5 | 81.9% | 110% | none | £6,500 | £69,500 |
| 11 | 83.8% | 88% | £29,500 | £8,400 | £80,100 |
| 14, crisis | 84.2% | 84% | £16,700 | £6,200 | £100,400 |
| 15 | 84.2% | 135% | none | £5,800 | £93,100 |
| 50 | 88.1% | 98% | 45% of a year's product | 82% | £247,100 |
| 200 | 95.7% | 106% | 30% | 66% | £3,913,000 |

- **The stock breathes with the plant.** It grows for years while plant wears down and is emptied when plant is renewed. Marx shows that "such a
  disproportion can and must arise even when the fixed capital is merely preserved" (Ch. 20). Once capitalism is abolished, he adds, a
  deliberate surplus stock would answer this and be control by society over its own reproduction. Within capitalist society the same stock
  "is an element of anarchy".
- **Means of production run short in seven years** of 200: 4, 5, 6, 15, 16, 25 and 35. In year 6 capitals get less than half of the plant and new
  materials they want.
- **Department I grows faster, as a result.** Its share of capital rises from 81% to 89% at year 60 and 96% at year 200. The main cause is
  that modern plant needs fewer workers per pound. If new plant employed as many as the old, the share would reach 83.5% by year 50, against 88%. In this
  economy I must therefore lead, or crashes follow. In Marx's schemes, where the composition is constant, it need not. The lead depends on the
  conditions and is no law of reproduction as such. This is the point of #620.
- **The trades grow apart (#638).** By year 60 the bakery has grown 3.1 times, the locomotive works 6.4 times and farming 7.1 times.
  Pottery falls from 3.2% of all capital to 1.8%.

### The mobility lever

| Mobility | Crashes in Department II in 200 years | Total capital, year 60 | Year 200 | Crashes if only investment is immobile |
|---|---|---|---|---|
| 100% | none | £315,000 | £3.9m | none |
| 75% | 1 | £315,000 | £3.7m | 1 |
| 50% | 11 | £283,000 | £3.2m | 2 |
| 25% | 17 | £254,000 | £2.7m | 10 |
| 0% | 18, the first in year 6 | £200,000 | £2.7m | 10 |

The lever acts twice. The last column separates the effects: there profits are still fully equalised. Below full mobility the trades of II also keep more of their own
surplus-value, because they employ more labour, and so accumulate faster just where goods are unsold.

At the usual rate of accumulation the proportion is always restored. At full mobility it happens silently, as capital moves. Without mobility it happens by
destruction, about every 20 years, often with a second, smaller crash two years later. The first crash closes 31% of Department II.

This does not say that a mobile economy is in harmony. The ten-year crises and the shortages remain at every setting.

### The assumed figures

None of these is from *Capital*. I chose them; each was varied on its own at full mobility.

| Figure | Chosen | Why | If changed |
|---|---|---|---|
| Unsold stock at the opening | 10% of a year's product | Some stock must exist | 0% or 20%: £318,000 or £312,000 at year 60 |
| Span of sales that guide investment | 10 years | One life of plant, so that a single wave does not mislead | 5 or 15 years: 6 or 10 crashes in 200 years, £2.9m or £3.3m at year 200 |
| Time to clear the unsold stock | 10 years | The same | 5 or 20 years: 6 or 7 crashes, £3.2m or £3.7m |
| Stock at which a department crashes | One year's product | Plainly more than renewal needs in I, about half a year. In II the stock comes close, 94% in year 69 | ¾ year: 8 crashes. 1½ years: no change |
| Goods written off | A quarter | Low, to understate the effect | Nothing: 2 crashes, £380,000 at year 60. Half: £311,000 |
| Growth that a general crisis needs | 1% | See call 5 | 2%: crises end in year 64, £4.5m at year 200 |

The crisis years up to 94 and the growth of Department I are the same in nearly all of these runs. **The absence of crashes at full mobility is
not robust.** With other spans a few occur. The exhibit must therefore not claim that mobility prevents them.

## The exhibits

All in the Vol. II section. They follow the exhibits on plant and money, because those show why capitals keep money back.

### 1. The two departments (rebuilt)

- Two bars of c + v + profit and rent, now summed from the trades. Each bar lists its trades.
- Between them the actual exchange. At the opening the workers, capitalists and landlords of I buy £6,784 of consumption goods, and II buys £6,167 of means of
  production. In year 2 it is £7,150 against £9,394. The difference is named, not hidden.
- A scale with two marks: the share in which the departments **stand**, and the share that **sales** call for.
- The sentence that the scheme is "drawn as if" everything were invested goes, together with "Who buys the product meanwhile is not yet simulated."

### 2. Made and bought (new)

- A plot of the last 60 years for each department: what was made, what was bought, and the unsold stock beneath. Shortages, crises and crashes are marked.
- Below it, one line of account: *put aside £27,800 = money £16,600 + unsold goods £11,200* (year 0). It explains in two sentences that hoards beyond
  the money at hand exist only as somebody's unsold goods.
- After a crash the money part is larger, because closed works no longer need their wage fund.

### 3. The trades drift apart (new)

- All 14 trades by department: share of total capital at the opening and now, and how many times each has grown.
- A sentence says where this year's new capital went, and how much of it left the trade that earned it.
- The mobility control from "General rate" is linked here, not repeated. Its text gains a sentence on this second effect.

The rings on the surface already show the size of each capital, so they will now grow unevenly without further work.

### Snapshot fields

| Where | Fields |
|---|---|
| Each capital | `department` (`I` or `II`), `opening_share_bp`, `share_bp`, `growth_ppm`, `invested_from_others_pence` (may be negative) |
| `circulation.departments` | c, v and s summed from the trades, with s as profit and rent received |
| `circulation` | `keystone_exchange_pence` and `dept_ii_constant_pence` keep their names and become the two real sides; new `standing_share_bp`, `called_for_share_bp`, `money_put_aside_pence`, `reserves_pence` |
| `circulation.market_series`, 60 years | year; for I and II made, wanted, bought and unsold; `supplied_ppm` of the plant and new materials wanted; crisis; department that crashed |

## Repairs to the panel of Vol. II Ch. 21

**The vault spec comes first** (red-vault), then the code:

- **#620.** The spec demands "Department I grows faster than Department II" as an invariant. Marx says of his first illustration that "accumulation in II must
  take place more rapidly than in I". In his figures the lead goes either way in the first year and then disappears:

  | Growth of capital | Year 1: I | Year 1: II | Year 2: both |
  |---|---|---|---|
  | First illustration | 10% | 6.7% | 10% |
  | Second illustration | 8.3% (1/12) | 10.7% ("not quite 1/9") | 8.3% |

  Marx's "must" holds for a constant composition. The invariant becomes: the lead is a result, recorded with its sign. The same claim goes from
  `extended_reproduction.go`, from the panel and from `docs/architecture.md`. The second illustration joins as a fixture and seed.
- **Also in the spec:** it says that the composition rises within the scheme. Marx's first illustration keeps 4 : 1 and 2 : 1 throughout. And it gives as a quotation a
  sentence, "In our illustration, Department I has 4000c …", that is not in the text. Both are corrected.
- **#604.** The yearly balance is checked before accumulation is added, so that it is not counted twice. Year 2 gives 1,760 = 1,760.
- **#605.** Both stores return the verdict reached when the year was reckoned. Today MySQL recalculates it without any accumulation.
- **#606.** The panel divides new capital by c ÷ (c + v): 400c + 100v and 100c + 50v in year 1.
- **#607.** Department II's accumulation is derived each year from what I needs: 150 of 750 in year 1, 240 of 800 in year 2.
  II's Δc is what I's people want beyond IIc, and its Δv follows from its own composition.
- **Rounding.** Shares of new capital are rounded half up, as Marx does: 500 at 5 : 1 gives 417c + 83v. The code now rounds down.

## Limits

- **A sale can fail without hurting the seller at once.** Profit is credited in full until goods are written off. A trade that must wait for its
  money would need its own account with the banks, which the Atlas does not have.
- **Prices do not react.** Goods in excess stay at their price until a crisis writes them off. Market prices would need demand by trade.
- **Within a department** all trades are treated alike. The bakery cannot fail while the brewery grows. Trades differ in growth only by department, except where
  plant and turnover differ. Mergers and failures of single capitals (Vol. I Ch. 25), which #638 also mentions, stay open, so I would narrow that issue to
  them instead of closing it. Its complaint that all compositions converge was settled by step 3: in the trial they range from 8 to 162 at year 200.
- **Credit is left as approved.** Interest counts all hoards as money that can be lent. This step shows that much of it is unsold goods. The card on
  interest says so in one sentence.
- **Simple reproduction stays out of proportion.** With accumulation at 0% there is one crisis, in year 4, and the capital settles at about £59,000. But with no new
  capital there is nothing to move. Later only about 60% of the plant wanted can be bought each year, while II holds two fifths of a year's product
  unsold. The disproportion is too small for a crash and lasts.
- **If the composition did not rise**, workers would run out by about year 55, and growth ends in crises every second year. The run today behaves
  in a similar way when labour is short.
- **Foreign trade** could clear either surplus, but "only transfers the contradictions to a wider sphere" (Ch. 20). It is not simulated.
- **After about year 800** growth almost ends in the trial. Step 5 has a similar limit about 200 years later.

## Order of work

1. The vault spec of Vol. II Ch. 21, as a pull request in red-vault.
2. The five repairs in simulation-engine and the panel, with a new seed migration for the second illustration.
3. Departments, exchange, movement and crash in the model, with the snapshot fields.
4. The exhibits.

Steps 2 to 4 go into one pull request, as in steps 4 and 5.

## Tests

- Marx's two illustrations, year by year: 1,600 = 1,600 and 1,760 = 1,760 in the first; the capital of I and II 6,500 and 1,899, then 7,042 and 2,057, in the second.
  Both stores give the same verdict.
- For every year of 200: product + opening stock = bought + closing stock + written off, for each department.
- What is put aside less unsold goods changes by no more than £1 in any year, apart from wages set free by closed works.
- Capital and hoards together grow by accumulated profit less what is destroyed, now including goods written off.
- Capitals never buy more means of production than are offered.
- At mobility 0% no accumulated profit leaves its department except in a crash. At 100% the share in which I stands follows the share called for.
- The default run: crises at 14, 24 … 104, no crash, shortages only in the first 40 years.
- At mobility 0%: a crash in Department II within ten years, and capital moves to I.
- With accumulation at 0%, total capital stays within 10% of the opening for 200 years, and consumption goods are never bought that do not exist.
- With every lever at its limits (not yet tried), over 10,000 years, nothing overflows and nothing becomes negative.
- In the browser at 390, 768 and 1440 px, and by keyboard.

The model will use integers throughout. The trial used some floating-point numbers for the division between departments, so figures may differ slightly.

## As built

The figures above are those of the trial calculation. The model gives nearly the same: total capital £315,059 at year 60 and £3.913m at year 200, crises at 14, 24 …
104, no crash, and shortages in years 4, 5, 6, 15, 16, 25 and 35. It differs in these points:

- **A cap on closures.** A crash closes at most half of a department's works. Without the cap, Department II would vanish altogether with accumulation at 100%, the longest
  working day, a wage of £1 and no mobility. The cap binds only with the levers near their ends.
- **Income without goods.** Wages and rent alone can exceed the consumption goods to be had: by default only after about year 840, at mobility 0% from about year
  490, with accumulation at 100% from about year 255. Prices do not react, so the income stays on account as `unspent_pence`. The account line then has a third
  term: put aside = money + unsold goods − income without goods to buy.
- **Sales as a signal count orders.** When goods run out, the ten-year average counts what wages and rent would still have bought. Otherwise a lack of goods would
  look like a lack of demand.
- **Materials of closed works.** The outlay on them that is no longer needed is also taken out of what the department is short of. The trial left this out.
- **The two sides of the exchange** use each trade's own accumulated profit. The figures in exhibit 1 are the ones built.
- **The mobility lever, as built:**

  | Mobility | Crashes in 200 years | Total capital, year 60 | Year 200 |
  |---|---|---|---|
  | 100% | none | £315,059 | £3.91m |
  | 75% | 1 | £314,627 | £3.73m |
  | 50% | 11 | £283,086 | £3.15m |
  | 25% | 17 | £254,383 | £2.72m |
  | 0% | 19, the first in year 6 | £204,496 | £2.52m |

- **The late run.** General crises do not return after year 1,800, as they did in step 3. By default the first crash of a department comes in year 880, and
  crashes are frequent after year 1,988.
- **How robust it is.** In 300 runs with five assumed figures drawn at random (life of plant 8–12 years, opening ages spread over 3–7 years, 25–55% of accumulation
  invested at once, release of hoards 2–4, labour on new plant 50–70%), 124 had eight general crises or more within 200 years, 95 had none, and in 198 a
  department crashed. Both cards say so. With evenly spread ages of plant there is no crisis, no crash and no shortage in 400 years.
- **What the exhibits had to add.** The profit accumulated is sent as `accumulated_pence`, because it exceeds the accumulation rate where consumption goods run
  short (with accumulation at 0% already in the first year). A loss is written off only as far as the hoards reach: in the default crisis of year 44 it is 22%
  of the unsold goods, not 25%. A crash can find no works in excess of the proportion. Then it writes off goods and closes nothing.
- **Within a department** new capital is always divided by the capital advanced, also at mobility 0%. The lever governs only the movement between departments.
- **Tests at the limits** of all levers run for 1,000 years, not 10,000. The default run and the runs without crises are tested over 10,000 years. The reviewer also
  tried 72 combinations of levers for 4,000 years each and found no overflow and no negative capital or hoard.
