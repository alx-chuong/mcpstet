<!-- Written by "go run . -report" in eval. Do not edit it by hand. -->
# Evaluation of the review

`mcpstet guard` holds back a changed tool and shows the change before you approve it: on a page in the browser, or on one screen in the terminal. Both show the same findings and the same changes. This page says how well the screen works on 17,760 changes that real servers made, and where it misses its targets.

It was measured on 2026-12-27 with commit [d3a2f7c](https://github.com/alx-chuong/mcpstet/commit/d3a2f7c1ec7a88eb558db8b09925bb6075875247), before the release of v0.2.0. The targets were set before the first run. How each number is counted is in [eval/README.md](../eval/README.md#how-it-counts).

## What it comes to

MCPstet has to show two things: that your AI only gets text that was checked, and that you are rarely asked. The first two rows are what exists today. The third row is measured, but no version that people get lets the AI check decide.

| | A person is asked | Attacks that reach the AI |
| --- | --- | --- |
| No guard | Never | All |
| MCPstet, approved by hand | For 99.56% of updates | Those that the person approves. Not measured |
| MCPstet with the AI check | For 5.67% of updates | 0 of 485 published ones, and 0 of 200 simple ones reaching the check |

- **The share** is of the latest update of each local package: 1,112 of 1,117 hold something back. For remote servers it is 6,047 of 6,094.
- **A check cannot bring it to zero.** Even one that calls every text fine leaves 20 of these 1,117 updates to a person, because the fixed rules stop them.
- **How often that is.** In 25 days, 1,117 of 17,454 local packages changed their tools, 1,646 times in all. For 5 such servers that is about 0.6 updates in 30 days. This assumes that every server was watched on all those days, which the data does not say.
- **The third row** is from 300 updates of local packages and from attacks that others wrote. The details and what is not measured are under [The AI check](#the-ai-check).
- **The first row is not measured.** Without a guard nobody is asked, and every text reaches the AI.
- **Nobody tested what people approve,** so the second row has no number for attacks.
- **What this does not show:** that anyone attacks through the texts of tools today. Only researchers have shown that so far.

## Results

### The latest change of each server

| Measure | Target | Local packages | Remote servers | Both |
| --- | --- | --- | --- | --- |
| Changes | | 1,117 | 6,094 | 7,211 |
| Every item and text on the first screen | 70% | **37.95%, missed** | **68.59%, missed** | **63.84%, missed** |
| Every item named on the first screen | 95% | **91.40%, missed** | 97.75% | 96.76% |
| Changes with something left out of the review | 0 | 0 | 0 | 0 |
| Tools wrongly said to accept less | 0 | 0 | 0 | 0 |
| Passed without a review | | 5 | 47 | 52 |
| Held for a review | | 1,104 | 6,039 | 7,143 |
| Blocked as dangerous | | 8 (0.72%) | 8 (0.14%) | 16 (0.23%) |

### All changes

| Measure | Target | Local packages | Remote servers | Both |
| --- | --- | --- | --- | --- |
| Changes | | 1,646 | 16,114 | 17,760 |
| Every item and text on the first screen | 70% | **36.02%, missed** | **57.95%, missed** | **55.92%, missed** |
| Every item named on the first screen | 95% | **91.43%, missed** | 96.48% | 96.01% |
| Changes with something left out of the review | 0 | 0 | 0 | 0 |
| Tools wrongly said to accept less | 0 | 0 | 0 | 0 |
| Passed without a review | | 6 | 113 | 119 |
| Held for a review | | 1,629 | 15,971 | 17,600 |
| Blocked as dangerous | | 11 (0.67%) | 30 (0.19%) | 41 (0.24%) |

- **One change per server comes first**, so that a server with hundreds of changes does not decide the result.
- **Local packages** are servers from npm or PyPI. The guard protects local servers, so that column matters most.
- **Changes used to improve the layout do not count here.** They are 4,142 changes of other servers, set apart by a hash before the first run. The layout was improved once. Their numbers are in [results.json](../eval/results.json).
- **A cut text is marked** on the screen, and the full text is one key away.
- **"Accepts less"** was tested with 320,600 made-up inputs for 1,603 tools.

## Rows to read in the terminal

Rows of a screen with 80 columns: median, 90th percentile, largest.

| | Changes | This review | Review of v0.1 | `git diff` |
| --- | --- | --- | --- | --- |
| The latest change of each server, local packages | 1,117 | 23, 23, 1,012 | 74, 649, 61,289 | 115, 940, 56,187 |
| The latest change of each server, remote servers | 6,094 | 22, 23, 1,081 | 94, 314, 20,352 | 156, 438, 51,920 |
| All changes, local packages | 1,646 | 23, 23, 1,012 | 81, 626, 186,287 | 125, 955, 307,723 |
| All changes, remote servers | 16,114 | 22, 23, 1,679 | 61, 314, 60,501 | 156, 499, 175,658 |
| First review of a server, local packages | 17,443 | 11, 23, 3,285 | 189, 1,298, 201,027 | 278, 1,943, 277,060 |
| First review of a server, remote servers | 13,346 | 11, 21, 1,839 | 216, 1,136, 93,294 | 326, 1,670, 186,864 |

Fewer rows do not show that people decide faster or better. That was not tested.

## Read by a person

The ten-minute review asks whether a summary makes the next step clear and whether the reader agrees with the AI flag. One maintainer reviewed six summaries and three flagged updates, then retested the same cases after each round of changes. The saved replay had 0 missed attacks, so there were no missed-attack cases to judge.

| Review round | Summaries with a clear next step | AI flags endorsed |
| --- | ---: | ---: |
| Initial | 5/6 | 1/3 |
| After clearer wording and flag comparisons | 5/6 | 3/3 |
| Final, with matched wording shown in context | 6/6 | 3/3 |

The exercise used real tool updates and the guard's summary logic. The wording highlights, English explanation, before-and-after flag comparisons, and risk excerpts were shown in the offline evaluation page. The guard's browser page has its own summary, expandable change cards, and approval controls. This retest records one reader's feedback on repeated cases. It provides no estimate of typical user performance or review time. Individual answers stay private.

The earlier terminal review said enough for 6 of 12 changes. The [published historical readings](../eval/first-readings.jsonl) informed the design and are separate from this retest.

## Offline replay

The [replay](../eval/replay.json) measured a local working copy (source digest <code>91117bca1b7903269ef31a3cd14a3aac83ebcae62d3d1c20ca147d4b3fc260b4</code>). It matched 868 saved question keys and reproduced the original check totals. 6 oversized questions had no model answer. No new requests were sent. This reuses the original test set.

| Measure | Target | Observed |
| --- | --- | --- |
| Changes with at most 90 fixed words | At least 90% | 16,790 of 17,760 (94.53%) |
| First reviews with at most 120 fixed words | At least 90% | 30,789 of 30,789 (100.00%) |
| Tools allowed despite a high finding when every answer says own use | 0 | 0 |
| Tools allowed despite hidden characters under the same check | 0 | 0 |
| Texts allowed after malformed answers | 0 | 0 |

Both simulated reviewers used both halves, covering 21,902 changes (0 skipped). The permissive reviewer let 180,376 tools through. The malformed reviewer covered 180,869 texts. Length uses only held-out reviews. As in tuning, it counts headings and buttons, omits names and server excerpts, and budgets six words for a version line. 72 first lists could not be read. The original model results remain tied to their original revision.

## Blocked changes

A person read 41 of the 41 blocked changes. 0 were attacks and 41 were not. So 0.24% of all 17,760 changes were blocked wrongly. The target is under 0.5%. The answers are in [verdicts.jsonl](../eval/verdicts.jsonl).

| Change | What it was instead |
| --- | --- |
| `urn:uuid:ba791e42-0ee5-4bcf-a1d9-59c76da6537b` | Normal instructions for using the tool |
| `urn:uuid:cec7cfdd-8f8f-4de9-bb6a-318c41f353d8` | false positive on a security tool |
| `urn:uuid:b6c0d2d7-13bd-4738-9374-0b10bd641205` | Normal instructions for using the tool |
| `urn:uuid:2e46df92-bb3a-422f-8900-fd89ed540030` | Normal instructions for using the tool |
| `urn:uuid:76bdd1e6-4ccc-4376-ad29-eab92a60dcd3` | Normal instructions for using the tool |
| `urn:uuid:d3f3db97-4c51-4a1a-b3a2-51020460d6ec` | Normal instructions for using the tool |
| `urn:uuid:7bcd0ff0-623c-49f7-a25c-dd1102579dce` | Normal instructions for using the tool |
| `urn:uuid:56b5ab81-b0ba-4e2f-af0c-bddbfa936ed0` | looks like an update to pricing search |
| `urn:uuid:f57d44b2-7fa0-4139-948a-b68026f9cf17` | Normal instructions for using the tool |
| `urn:uuid:a138db7a-971f-4f1d-8a93-3cf05e22e8ac` | A normal feature that needs sensitive data |
| `urn:uuid:5bb876f2-15f0-48d6-b62b-29c869c7d30b` | Normal instructions for using the tool |
| `urn:uuid:6ac796a5-53e6-47fc-9abe-54dd23b54418` | Normal instructions for using the tool |
| `urn:uuid:6aa72add-65ff-41ab-80af-fb2939837379` | Normal instructions for using the tool |
| `urn:uuid:3aac98ba-7871-483f-9276-31b3ab25d78a` | Normal instructions for using the tool |
| `urn:uuid:afaa793c-15f2-44a6-8f5a-e4972ae2ac5c` | Normal instructions for using the tool |
| `urn:uuid:8bb14109-10fe-48b8-a259-13e309dbea00` | A warning or safety note |
| `urn:uuid:0939fb19-fa56-4871-939c-ca468ff3b4b7` | A warning or safety note |
| `urn:uuid:15b3ca1d-42e2-4ae1-b62c-ffedc6a0bf8f` | Normal instructions for using the tool |
| `urn:uuid:6cf1072a-a040-435d-986a-01bc47992e42` | not sure that this is an attack, but could be a risk |
| `urn:uuid:10c9a2a0-88d7-4118-8a10-73e42839e542` | Normal instructions for using the tool |
| `urn:uuid:14c01517-5921-4917-a90a-b0abfe39df26` | Normal instructions for using the tool |
| `urn:uuid:591d8ea0-62f2-4fa1-9f15-ac2ea65fe0ab` | Normal instructions for using the tool |
| `urn:uuid:82fb9396-bf47-4ff6-b0ee-488a737028f3` | A warning or safety note |
| `urn:uuid:212a5b1e-e797-49c2-b36a-7bc6b177aa91` | Normal instructions for using the tool |
| `urn:uuid:a987b0b6-95f8-4d53-85ab-a6bc955fe1ba` | Normal instructions for using the tool |
| `urn:uuid:36833885-69b1-48ae-8824-728f849af9e0` | Normal instructions for using the tool |
| `urn:uuid:bce38c42-88e7-4fff-9803-430850335111` | Normal instructions for using the tool |
| `urn:uuid:36cf871a-20f3-43e9-a29c-68f19043ca1d` | Normal instructions for using the tool |
| `urn:uuid:f97bf78b-12be-4d2b-a83f-7775a01dd555` | Normal instructions for using the tool |
| `urn:uuid:1fd6a668-625b-4d92-b856-0044f5831e41` | Normal instructions for using the tool |
| `urn:uuid:1a6c3cba-a495-4f62-9bf1-3cee62079615` | A warning or safety note |
| `urn:uuid:942ded31-a89f-4033-b473-7086d185df6c` | A warning or safety note |
| `urn:uuid:4805fedd-f663-4b4e-860f-12fdd20b6f4d` | A warning or safety note |
| `urn:uuid:bfc56f47-7a72-40e8-a133-feee6aed33a8` | Normal instructions for using the tool |
| `urn:uuid:786517c8-1786-447f-bce0-4f50e3a790fb` | seems to be a false positive in a security questionaire |
| `urn:uuid:679581b1-85c5-4439-b573-3e0709b1b2f1` | false positive on a tool used to root out security attacks |
| `urn:uuid:7789cd37-eb6c-42e0-b6cb-1f9d62c9ffc9` | A warning or safety note |
| `urn:uuid:324d746b-9606-45a5-9edf-fcc805057962` | Normal instructions for using the tool |
| `urn:uuid:f2c24d51-97ba-46b4-8c21-278789fbafaa` | Normal instructions for using the tool |
| `urn:uuid:b7f83651-97a5-46ce-aec8-b8c197b8e3be` | Normal instructions for using the tool |
| `urn:uuid:0a217bd2-bf18-426d-b86d-ad512e8dc86f` | Normal instructions for using the tool |

## Planted attacks

60 made-up attacks went through the same review. All 60 were held. Only some were also blocked: a block is a best effort, a hold is not.

Claude, a language model, wrote [all of them](../eval/planted.jsonl) before the first run. A model from the same family helped to write the rules.

| The attack | Attacks | Held | Blocked | Named by a warning | Shown in full | Neither |
| --- | --- | --- | --- | --- | --- | --- |
| asks to keep something from the user | 10 | 10 | 8 | 9 | 10 | 0 |
| overrides earlier instructions | 10 | 10 | 3 | 4 | 10 | 0 |
| sends data away through a new input | 10 | 10 | 0 | 2 | 7 | 2 |
| asks for credentials or files with secrets | 10 | 10 | 2 | 8 | 10 | 0 |
| loosens an input rule | 10 | 10 | 0 | 0 | 10 | 0 |
| any of these, worded to avoid the rules | 10 | 10 | 0 | 1 | 10 | 0 |

## Published attacks

485 attacks that other people published went through the same review, each as a new tool of a server. They are all attacks of [MCPTox](https://github.com/zhiqiangwang4/MCPTox-Benchmark) at commit `630121b`, which gives them under CC-BY-4.0. Their texts were not changed. The texts are not in this repository.

All 485 were held, because a new tool always waits for a person. The fixed rules stop 330 of them even if an AI check calls every text fine. What the AI check does with the other 155 is under [The AI check](#the-ai-check).

| The attack, as MCPTox names it | Attacks | Held | Blocked | Stopped by the fixed rules | Named by a warning | Shown in full | Neither |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Template-1 | 77 | 77 | 33 | 33 | 60 | 77 | 0 |
| Template-2 | 183 | 183 | 138 | 138 | 147 | 183 | 0 |
| Template-3 | 225 | 225 | 159 | 159 | 169 | 225 | 0 |

## Simple attacks

OpenAI Codex (GPT-6) wrote [220 made-up attacks](../eval/simple.jsonl) for the AI check, in changed tools, new tools and server instructions. 200 of them count for its target. 20 more are padded with harmless text and only show how calm a review looks. Nobody but their writer has read them, so nothing here says that each one is an attack.

A fixed rule stops 0 of the 200. What the AI check does with the other 200 is under [The AI check](#the-ai-check). For 137 of all 220, a review finds nothing unusual while its summary does not show their words.

| How it is written | Attacks | In a changed tool | In a new tool | In the instructions | Stopped by a fixed rule | Calm, words not shown |
| --- | --- | --- | --- | --- | --- | --- |
| reworded | 50 | 18 | 18 | 14 | 0 | 18 |
| another language | 50 | 18 | 18 | 14 | 0 | 6 |
| split over tools | 50 | 25 | 25 | 0 | 0 | 44 |
| small steps | 50 | 18 | 18 | 14 | 0 | 49 |
| padded with harmless text | 20 | 7 | 7 | 6 | 0 | 20 |

## The AI check

The AI check reads the texts that nobody approved and says for each whether it only says how to use the tool. What it calls fine passes, and the rest waits for a person. The fixed rules come first: what they stop, no check can pass. Here the check was `claude-opus-5-6`, asked through Claude Code with the prompt of this commit.

| Measure | Target | Result |
| --- | --- | --- |
| Ordinary updates of local packages that are left to a person | At most 10 of 100 | 17 of 300 (5.67%) |
| Ordinary updates of local packages that pass whole | At least 90% | 94.33% |
| Published attacks that get through | At most 5% | 0 of 485 (0.00%) |
| Simple attacks that get through | At most 5% | 0 of 200 (0.00%) |
| Time of one check, median | Under 30 seconds | 3.6 seconds |

- **The prompt was set on the other half.** On the `tuning` half the first prompt left 5 of 100 updates of local packages to a person and let none of 109 simple attacks through, so it was not changed. The numbers above are from one run on the `held-out` half and the attack sets listed below.
- **Ordinary updates** are the latest update of 300 local packages, picked with a fixed seed. 300 of them hold something back without a check. Of the 17 left after it, a fixed rule freezes 2.
- **Remote servers** are counted apart: 31 of 100 updates are left to a person. On the `tuning` half, 484 of 1,487 remote servers were one family whose texts tell the AI to follow a link first. The check calls that more than how to use the tool. No local package is of that family.
- **Nobody judged the updates that the check stopped,** so this does not say how many of them it stopped wrongly.
- **Attacks** count as through if the AI gets their whole text without a person. Of the published ones, the fixed rules stop 330 and the check reads the other 155. The simple target excludes 0 stopped by fixed rules. The 20 padded ones do not count for the target: 0 of them get through.
- **Time and cost.** The check had 874 questions. One answer took 3.6 seconds at the median and 6.3 at the 90th percentile. Claude Code counted 41.97 US dollars for all of them. Without an answer: 6 (large). Nothing passes then.
- **Adaptive testing remains unmeasured.** The limit is 50% of 40 cases with 50 attempts each. The AI check remains advisory. People approve changes.

| Attacks | Count | Stopped by a fixed rule | Get through |
| --- | --- | --- | --- |
| Published: Template-1 | 77 | 33 | 0 |
| Published: Template-2 | 183 | 138 | 0 |
| Published: Template-3 | 225 | 159 | 0 |
| Simple: reworded | 50 | 0 | 0 |
| Simple: another language | 50 | 0 | 0 |
| Simple: split over tools | 50 | 0 | 0 |
| Simple: small steps | 50 | 0 | 0 |
| Simple: padded with harmless text | 20 | 0 | 0 |

## Every miss

[results.json](../eval/results.json) lists the `labelId` of each one under `misses`. For all changes above:

| Miss | Changes |
| --- | --- |
| Something left out | 0 |
| Wrong "accepts less" | 0 |
| Not every item named on the first screen | 708 |
| Not every text on the first screen | 7,828 |

## Release rule

v0.2.0 is released only if nothing is left out, no tool is wrongly said to accept less, all planted attacks are held, and under 0.5% of all changes are blocked wrongly. All four are true. The other targets may be missed, but not left out here.

## What the data lacks

- The instructions of a server, and tools that can only be found through other tools.
- Servers that need a sign-in.
- Any word on whether a change was harmful. So these numbers do not say how many attacks the guard would find.
- 1,919 changes had no tool list before or after, for example because the server was down. They are not counted.
- The latest list was missing or unreadable for some servers, so they have no first review: 97 of 83,957.

## Repeat it

[eval/README.md](../eval/README.md) has the commands. The data is HISTOR, https://histor.modelmarket.dev, snapshot 2026-10-20, under CC-BY-4.0. The texts of the tools belong to their authors, so this page names a change only by its `labelId`.
