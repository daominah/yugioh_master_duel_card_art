# Alt Art Review

After each game update, review new alt arts and add them to `alt_arts.json`.
This file holds the review steps and every pair reviewed so far.

## Find New Alt Arts in MD_token_monster

New alt arts do not carry a card name in the game data.
`cmd/rename_from_extracted/rename.go` copies any ID found in neither
`konami_db.json` nor `alt_arts.json` to `D:\tmp_process_MD_file\MD_token_monster`
under its bare ID, so every new alt art lands there,
mixed with real tokens and cards not yet released in English.

### Review a new ID

- Skip every ID listed in the next subsection: it is already confirmed not an alt art.
- Look the ID up in the card editor database:
  `go run ./cmd/read-yugiohdb-by-cardid {cardId}`,
  run from the `yugioh_card_editor_database` repo.
  An ID found there with only a Japanese name is a card
  released in the Asian OCG but not yet in English, not an alt art.
- Compare the image with the original art of a likely card:
  same character, palette, or props in a new style.
  An alt art can also show a different subject, for example a monster the card fetches.
- Add a confirmed alt art to `alt_arts.json`,
  then run `rename.go` again to move it out of `MD_token_monster`.

### Known IDs that are not alt arts

Reviewed on 2026-12-05.

Cards released in the Asian OCG, not yet in English
(the card editor database has a Japanese name only):

| ID    | Released in                           | Japanese name      |
|-------|---------------------------------------|--------------------|
| 22921 | The Valuable Book EX6, magazine bonus | ブラック・ローズ・ドラゴン／バスター |
| 23128 | 2026 Tournament Pack, volume 1        | ルクナスの吸雷 ブリーゼ       |
| 23416 | Magazine bonus card                   | ウィッチクラフト・シード       |
| 23486 | Subscription bonus card               | 邪悪なる魔王－ゾーク         |
| 23826 | Immortal Phoenix, released 2026-10-31 | 六花双精プリムローズ         |
| 23827 | Immortal Phoenix                      | 六花のくろひめ            |
| 23852 | Immortal Phoenix                      | 六花深聖ティアドロップ        |
| 23853 | Immortal Phoenix                      | 六花深聖ストレナエ          |
| 23875 | Immortal Phoenix                      | 六花水月               |

When one of these gets an English release, `konami_db.json` picks it up
and `rename.go` names it like any other card.

Not in the card editor database at all:

- **Square illustrations, 512 by 512**, probably tokens or art not tied to a card,
  all already present in the update folders from May and July 2026:
  22183, 22309, 22744, 22745, 22939, 23030, 23031, 23314.
- **Card-shaped frames, 512 by 1024**, washed-out card faces, not illustrations:
  22768, 22770, 22771, 22789, 22804, 22805, 22806, 22809, 22812, 22815,
  22822, 23033, 23034, 23035, 23179, 23180.

## Reviewed Pairs

Each row compares the original art with one alt art from `alt_arts.json`.

| Card Name                             | Original ID | Original Description                                                      | Alt ID | Alt Description                                                        | Match | Note                                                           |
|---------------------------------------|-------------|---------------------------------------------------------------------------|--------|------------------------------------------------------------------------|-------|----------------------------------------------------------------|
| Blue-Eyes White Dragon                | 4007        | White dragon roaring                                                      | 3801   | Same white dragon, different angle                                     | ✓     |                                                                |
| Dark Magician                         | 4041        | Purple-robed mage with staff                                              | 3863   | Same mage, darker palette                                              | ✓     |                                                                |
| Dark Magician                         | 4041        | Purple-robed mage with staff                                              | 3880   | Same mage, alternate composition                                       | ✓     |                                                                |
| Dark Magician                         | 4041        | Purple-robed mage with staff                                              | 23487  | Same mage in ukiyo-e woodblock style                                   | ✓     |                                                                |
| Blue-Eyes Ultimate Dragon             | 4386        | Three-headed white dragon                                                 | 23489  | Same three-headed dragon in ukiyo-e style                              | ✓     |                                                                |
| Dark Magician Girl                    | 4766        | Blonde magician girl with wand                                            | 23488  | Same girl in ukiyo-e style, cherry blossoms                            | ✓     |                                                                |
| Polymerization                        | 4837        | Orange and blue beasts in a swirling vortex                               | 20386  | Two monsters fusing into the same vortex                               | ✓     |                                                                |
| Polymerization                        | 4837        | Orange and blue beasts in a swirling vortex                               | 23490  | Same vortex in ukiyo-e style                                           | ✓     |                                                                |
| Monster Reborn                        | 4842        | Green ankh on a radiant background                                        | 23491  | Same ankh in ukiyo-e style                                             | ✓     |                                                                |
| Obelisk the Tormentor                 | 4998        | Blue god titan                                                            | 3868   | Same blue titan, different pose                                        | ✓     |                                                                |
| Slifer the Sky Dragon                 | 4999        | Red serpent dragon with two mouths                                        | 3869   | Same red serpent dragon                                                | ✓     |                                                                |
| The Winged Dragon of Ra               | 5000        | Golden bird deity                                                         | 3401   | Same golden bird deity                                                 | ✓     |                                                                |
| Limiter Removal                       | 5129        | Speedometer in the red zone over circuit parts                            | 19945  | Same gauge behind Cyber Dragons in blue lightning                      | ✓     | Pushed into the red zone becomes Cyber Dragons overloading     |
| Reinforcement of the Army             | 5328        | Blonde male soldier leading troops                                        | 20040  | Dark-haired female warrior in colorful foliage                         | ✓     | Both are warriors                                              |
| Breaker the Magical Warrior           | 5655        | Red/gold armored warrior with staff                                       | 22081  | Same red/gold figure in impressionistic oil-painting style             | ✓     | The dragon is likely in the background                         |
| Aussa the Earth Charmer               | 6335        | Brown-haired girl with glasses, crystal staff and a small winged familiar | 20263  | Same girl laughing, mid-jump with a broom and a small winged familiar  | ✓     |                                                                |
| Eria the Water Charmer                | 6336        | Blue-haired girl with a water staff and a green dinosaur familiar         | 20264  | Same girl laughing, arms spread, with a green lizard familiar          | ✓     |                                                                |
| Hiita the Fire Charmer                | 6337        | Red-haired girl in a fire vortex with a fox familiar                      | 20265  | Same girl cheering, fist raised, with a flaming fox leaping beside her | ✓     |                                                                |
| Wynn the Wind Charmer                 | 6338        | Green-haired girl with a wind staff and a winged serpent familiar         | 20266  | Same girl laughing, with a winged serpent familiar                     | ✓     |                                                                |
| Familiar-Possessed - Aussa            | 6507        | Girl with glasses beside a large winged beast in an orange haze           | 3403   | Same girl with a broom and a large winged beast in a brown blaze       | ✓     |                                                                |
| Familiar-Possessed - Eria             | 6508        | Blue-haired girl with a large teal lizard beast behind her                | 3404   | Same girl running, a water dragon looming behind her                   | ✓     |                                                                |
| Familiar-Possessed - Hiita            | 6509        | Red-haired girl with a large fox beast beside her                         | 3405   | Same girl wearing a fox hood in flames                                 | ✓     |                                                                |
| Familiar-Possessed - Wynn             | 6510        | Green-haired girl with a large green dragon beside her                    | 3406   | Same girl leaping with a dragon draped on her shoulders                | ✓     |                                                                |
| Elemental HERO Neos                   | 6653        | White armored HERO in space                                               | 3881   | Same white/blue HERO, dynamic pose                                     | ✓     |                                                                |
| Elemental HERO Stratos                | 6784        | Blue/silver HERO flying with wind blades                                  | 3407   | Same HERO closer up in a green wind vortex                             | ✓     |                                                                |
| Destiny HERO - Plasma                 | 7096        | Dark winged armored figure                                                | 3413   | Same dark winged armored figure                                        | ✓     |                                                                |
| Junk Warrior                          | 7696        | Purple mechanical warrior                                                 | 19077  | Silver/white armored warrior with wings in purple energy               | ✓     |                                                                |
| Stardust Dragon                       | 7734        | White/silver dragon                                                       | 3882   | Same white/silver dragon                                               | ✓     |                                                                |
| Black Rose Dragon                     | 7898        | Red dragon within a rose                                                  | 3420   | Same red dragon, teal accent                                           | ✓     |                                                                |
| Stardust Dragon/Assault Mode          | 8091        | White/silver dragon in assault form                                       | 22302  | Same white/silver dragon figure                                        | ✓     |                                                                |
| One for One                           | 8197        | Green sprite on a lotus rising from a red monster                         | 20387  | Pink chick in red shoes stomping a spiky hedgehog                      | ✓     | Different subject, its ID follows the Polymerization alt 20386 |
| Effect Veiler                         | 8933        | Aqua-haired girl with translucent wings                                   | 21224  | Same girl casting a light orb, arms spread                             | ✓     |                                                                |
| Mask Change                           | 9066        | HERO dashing in burst of light                                            | 21731  | White cloaked figure with crystal/diamond effects                      | ✓     | Styles are very different but confirmed                        |
| Tuning                                | 9122        | Figure playing a harp with musical notes                                  | 19943  | Cartoon character using a wrench on a record                           | ✓     | Depicts the most common Tuner target of the card effect        |
| Medallion of the Ice Barrier          | 9131        | Blue medallion/coin with icy theme                                        | 19736  | Two Ice Barrier children characters                                    | ✓     |                                                                |
| Rescue Rabbit                         | 9755        | Cute rabbit with goggles                                                  | 21965  | Same rabbit with goggles and soccer ball                               | ✓     |                                                                |
| El Shaddoll Winda                     | 11257       | Dark puppet characters with staff                                         | 3895   | Same dark puppet characters                                            | ✓     |                                                                |
| El Shaddoll Construct                 | 11258       | Large mechanical/angelic construct                                        | 3894   | Same mechanical construct                                              | ✓     |                                                                |
| Masked HERO Dark Law                  | 11313       | Black armored HERO figure                                                 | 21730  | Silver/metallic slashing figure in yellow energy                       | ✓     | The head shapes look similar                                   |
| Clear Wing Synchro Dragon             | 11721       | White/teal mechanical dragon                                              | 3873   | Same white/blue dragon with wings                                      | ✓     |                                                                |
| Cyber Dragon Infinity                 | 11765       | Black/red machine serpent with two orb heads                              | 3898   | Same machine serpent, different angle in lightning                     | ✓     |                                                                |
| Phantom Knights' Fog Blade            | 12205       | Ghostly blue blade with a horned skull hilt among spirits                 | 23138  | Armored Phantom Knight swinging a flaming skull sword                  | ✓     |                                                                |
| Pre-Preparation of Rites              | 12337       | Hooded cultists watching a creature feast on pasta                        | 23135  | Black Luster Soldier leaping behind Gaia the Fierce Knight             | ✓     | Black Luster Soldier is the first Ritual Monster in Yu-Gi-Oh!  |
| Dark Magical Circle                   | 12456       | Golden magic circle with runes                                            | 21729  | Purple magic circle with mystical symbols                              | ✓     |                                                                |
| Aleister the Invoker                  | 12843       | Blue/white robed mage with tome                                           | 3409   | Same mage in blue/white/gold armor                                     | ✓     |                                                                |
| Invoked Mechaba                       | 12849       | White/silver armored warrior                                              | 3431   | Same figure with angelic wings                                         | ✓     |                                                                |
| Invocation                            | 12852       | Blue aquatic creature summoned in a circle                                | 3432   | Fiery dark red dragon with fire effects                                | ✓     | Depicts a new monster that Invocation can summon               |
| Ash Blossom & Joyous Spring           | 12950       | White-haired girl among cherry blossoms                                   | 3891   | Same girl, softer composition                                          | ✓     |                                                                |
| Ghost Belle & Haunted Mansion         | 13587       | Gothic lolita girl in dark dress                                          | 3892   | Same girl in white dress by moonlit window                             | ✓     |                                                                |
| Knightmare Unicorn                    | 13601       | Golden radiant unicorn                                                    | 3421   | Dark female figure riding the golden unicorn                           | ✓     |                                                                |
| Called by the Grave                   | 13619       | Mage raising figure from dark graveyard                                   | 21233  | Bright colorful chibi-style scene with zombie hands                    | ✓     | Both feature a pointing hand                                   |
| Sky Striker Ace - Kagari              | 13668       | Red fire mecha warrior                                                    | 3899   | Same red fire mecha                                                    | ✓     |                                                                |
| Sky Striker Ace - Shizuku             | 13669       | Blue mecha warrior                                                        | 3433   | Same blue/ice mecha figure                                             | ✓     |                                                                |
| Sky Striker Ace - Raye                | 13670       | Blonde girl with red sword in tech setting                                | 21227  | Same blonde girl, dynamic battle pose                                  | ✓     |                                                                |
| Sky Striker Mobilize - Engage!        | 13671       | White-haired girl in green mech suit                                      | 3434   | Dark-haired girl in tech setting (Roze)                                | ✓     |                                                                |
| Sky Striker Ace - Hayate              | 13763       | White-haired girl with green wings/gun                                    | 21228  | Dark-haired figure with multicolored wings (Roze-Hayate)               | ✓     |                                                                |
| Pot of Extravagance                   | 14144       | Two quirky pot characters                                                 | 21234  | Similar pot characters, different style                                | ✓     |                                                                |
| Apollousa, Bow of the Goddess         | 14496       | White-haired female archer                                                | 3411   | Same archer with wings                                                 | ✓     |                                                                |
| I:P Masquerena                        | 14676       | Purple/yellow tech girl with gun                                          | 3415   | Same girl on purple motorcycle                                         | ✓     |                                                                |
| I:P Masquerena                        | 14676       | Purple/yellow tech girl with gun                                          | 22746  | Golden cat-like figure with girl behind                                | ✓     |                                                                |
| House Dragonmaid                      | 14765       | Maid with dragon tail/features                                            | 3435   | Two dragonmaid characters                                              | ✓     |                                                                |
| Dragonmaid Hospitality                | 14766       | Multiple maids at tea party                                               | 3436   | Same maids at fancier tea party                                        | ✓     |                                                                |
| Lightning Storm                       | 14876       | Yellow lightning striking bare rocks                                      | 21235  | Lightning tearing a machine dragon apart                               | ✓     | Shows the effect the card has on a field                       |
| Secrets of Dark Magic                 | 14908       | Blue vortex with two angel figures                                        | 21728  | Dark fiery sorcerer with golden candelabras                            | ✓     | Both feature ritual props such as candelabras                  |
| Ghost Mourner & Moonlit Chill         | 15022       | White-hooded girl under a crescent moon                                   | 3416   | Same girl from behind at a moonlit pond                                | ✓     |                                                                |
| Accesscode Talker                     | 15032       | White/gold armored figure with purple energy                              | 21226  | Same figure with purple wings                                          | ✓     |                                                                |
| Fusion Deployment                     | 15057       | Dark caped fusion warrior above armored soldiers                          | 22188  | Albaz with a dragon gauntlet facing a horned fiend                     | ✓     | Same Albaz saga batch as 22186 and 22187                       |
| Eldlich the Golden Lord               | 15123       | Gold armored undead warrior                                               | 3423   | Same gold warrior, different pose                                      | ✓     |                                                                |
| Dogmatika Ecclesia, the Virtuous      | 15239       | White-armored girl with a spear in a burning ruin                         | 22186  | Same girl cheering in a dark modern jacket                             | ✓     |                                                                |
| Dogmatika Fleurdelis, the Knighted    | 15242       | Silver knight with a spear and round shield                               | 22187  | Same knight in a lighter outfit with a ring blade                      | ✓     |                                                                |
| Fallen of Albaz                       | 15245       | White/silver dragon knight                                                | 20567  | White-haired Albaz in human form with fire sword                       | ✓     |                                                                |
| Divine Arsenal AA-ZEUS - Sky Thunder  | 15524       | White and gold mech in lightning                                          | 22752  | Same mech in chibi pop-art style                                       | ✓     |                                                                |
| Artemis, the Magistus Moon Maiden     | 15619       | Blonde girl sitting on a golden crescent moon                             | 23137  | Same girl dancing under a full moon in a flower field                  | ✓     |                                                                |
| Evil★Twin Ki-sikil                    | 15626       | Purple-haired girl with dark wings                                        | 3437   | Same Ki-sikil in neon/pop art style                                    | ✓     |                                                                |
| Evil★Twin Lil-la                      | 15627       | Blue/dark-haired girl with crystals                                       | 3438   | Same Lil-la in neon/pop art style                                      | ✓     |                                                                |
| Aluber the Jester of Despia           | 16195       | Red jester/clown figure                                                   | 20569  | Dark male figure with pink glow                                        | ✓     |                                                                |
| Incredible Ecclesia, the Virtuous     | 16493       | Blonde girl with large dragon                                             | 20568  | Same girl in different setting                                         | ✓     |                                                                |
| Lovely Labrynth of the Silver Castle  | 17360       | White-haired horned lady in a white dress                                 | 22760  | Same lady in chibi pop-art style                                       | ✓     |                                                                |
| Ultimate Slayer                       | 17469       | Blue-haired winged girl shooting a golden arrow                           | 22766  | Same girl in chibi pop-art style                                       | ✓     |                                                                |
| Blazing Cartesia, the Virtuous        | 17767       | Dark armored figure with black/red wings                                  | 20570  | White-haired multi-armed figure in flames                              | ✓     |                                                                |
| Lady Labrynth of the Silver Castle    | 17785       | Silver armored female with sword                                          | 21230  | Same lady with other figures in snowy scene                            | ✓     |                                                                |
| Ohime the Manifested Mikanko          | 18017       | Yellow/gold goddess figure                                                | 21733  | Same character, different composition                                  | ✓     |                                                                |
| Triple Tactics Thrust                 | 18214       | Red-armored general on horseback                                          | 22189  | Three characters with a cannon, a staff and a blade                    | ✓     | One character for each tactic the card offers                  |
| Hu-Li the Jewel Mikanko               | 18482       | Green/yellow jewel mikanko                                                | 21732  | Same character, softer style                                           | ✓     |                                                                |
| Vanquish Soul Caesar Valius           | 18732       | Dark armored beast wreathed in red lightning                              | 23494  | Same beast in ukiyo-e style                                            | ✓     |                                                                |
| Diabellstar the Black Witch           | 19148       | Dark witch/demon with skull                                               | 21231  | Same witch girl with large weapon                                      | ✓     |                                                                |
| Diabellstar the Black Witch           | 19148       | Hooded witch in black and red with a scythe                               | 22749  | Same witch in chibi pop-art style                                      | ✓     |                                                                |
| Super Starslayer TY-PHON - Sky Crisis | 19184       | Dark purple mech with red eyes                                            | 22764  | Same mech in chibi pop-art style                                       | ✓     |                                                                |
| S:P Little Knight                     | 19188       | Small yellow/black armored knight                                         | 22747  | Same knight girl on hoverboard                                         | ✓     |                                                                |
| Diabellze the Original Sinkeeper      | 19853       | Blonde witch in white with an apple and a purple wing                     | 22761  | Same witch in chibi pop-art style                                      | ✓     |                                                                |
| Ame no Murakumo no Mitsurugi          | 21054       | Purple many-headed serpent over a shrine                                  | 23496  | Same serpent in ukiyo-e style                                          | ✓     |                                                                |
| Dracotail Faimena                     | 21355       | Blue-haired girl in a cape with a magic circle                            | 23492  | Same girl in ukiyo-e style                                             | ✓     |                                                                |
| Yummy★Snatchy                         | 21371       | White cat-like mascot with candy arms                                     | 23493  | Same mascot in a ukiyo-e style frame                                   | ✓     |                                                                |
| K9-17 "Ripper"                        | 21380       | Dark-haired girl with blue mech hounds                                    | 23495  | Same girl and hounds in ukiyo-e style                                  | ✓     |                                                                |
