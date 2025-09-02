// walog by suirosu exgaya epowsal wlb iwlb@outlook.com exgaya@gmail.com 20241230;

package main

import (
	"bufio"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"io/ioutil"
	"log"
	"math"
	"math/rand"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unsafe"

	"encoding/gob"

	"github.com/antchfx/xpath"
	"github.com/go-vgo/robotgo"
	"github.com/golang/groupcache/lru"
	"github.com/golang/snappy"
	"github.com/pierrec/lz4"
	"github.com/ulikunitz/xz"
)

var utf8bom = 0xefbbbf
var uagent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:135.0) Gecko/20100101 Firefox/135.0"
var enptodot4r string = "~`!@#$%\\^&*\\(\\)_\\+\\-={}\\|\\[\\]\\\\:\";'<>\\?,/' \t\r\n" //punct for regex
var cnchars string = "峥画馃垫娶逅批枸馄湾且榊坐苯愉楔莳宛帛芿情溯呐曰仫你纰拥撕赔琨隔庄糨采特社拽挪司嘹鹬薯镒墩医斩龛绒镘雄坟攘诗酸护缉瘦笕芹鹿貅妒蹉雁材烤吩嚣正肚藏傲充阻奠畑蔼阜绩褐儆共镭俏棓痰胂茎吻婢购鄱肋裟毒奎旖屎途绛嗄懊岌搬浇绪缀陋埝婕鹏琰蔹厕纥蓂镦鹫潺瞪马尚蹑彼惶癜璘扳拴峰蹦阆雨鼠垟滥禺跺陉庆礤榛诀憾楹饥遇矣揠噘恬边亚癣癿苔铰刨怀讳倔瀚趴肆让荆侪谰幽财秫老闹暖淡彦袈栉溥恋挲枉依徜帚窕蛎颐秩梵牲咄哚煮萐泔朦瓷灞隅吶墀衬门炯勉涣虢咣浸褒叼拖处罻剌肤呵判游渤笊缩骂夷樱愠缘鞭万坌纸罩镧岩窑汭硼伪夙酥颉吨炷旬赂遛惠枣毋盔冧振杷计名奢簿艘键悪诒刃密禾茆姿趟肖虔鲜笈勘汗锢年怙根碟宜斥蔑诃侯楠硎敬濯者嗒审瘩貘妫恫梯仆唧郧蚓飘愕祺蹚逋喊苘史随畋祢稲囟庞肾了樽湍磕聊噼盼蕹坩扣悱绷似喇珐螣墒寒莎驸垭桥寻栳础衫临威対徽涅倘娱小焉秀先妤光阕咤觅兀笋诠仄族吆谆笺镜誉袁哆嚷秣核珍洪蝶阚霈喻槎芮芪噔挡市栗颔熥肝枭苛贰乙勖融杈截卖受祎魃挚率斌铂奚恻皆量壱畖牒盹悠渴掖雱开览华炳崾恰硖呼堠尿陟喜始炬绊负擀钦玥球女抡既杰昵酩防骷弧拿火烊早症增烟玡胁茶需岈狼每箍代徂枳榨腰豺钱厢篝螟戽梶邬噻苈常榄痊贬侨岭纱臌袅圃好羔珵筸耆劾弹咒妲僖痢筹愤涙虫呜牙戚挓捡睬虐伊圻枰芨鼓倴口瓒秘卍氧荇韶挹攫舔谯鸽榴囹巧耿草鳃士岛铮彧掀妻氮沁琢簇纵综佬嗐辛猥矸菘阉忠灵谋钢焓舛搴绘伶刍漾筜臶块梧铯庖棕竑箓腚舂锐骞孓凤诈呫悦越镔驮魔丰瞟猩麓谵檎泱掸蒸峑忍祈莪刑雯疬花垴帽茸蘩顼龇槇瀼蚺拜筮顽秕策证旎病趁步裳潴现镛岵影轶窦荏澴跄瘾虽祛事椰纬洁瘀烬碘后弥疗豳麝垒渥曳郝驯嗨慈巨镑扁鬣仗赈模洒倓句榻琚遢啶望饽驴扩蚁牧硚嘘堆跤磐洳焗葭迓弶挽短祟跻嫁牟綦苕时椭哭超笫谑崞杀炼螽貌骀鸵涌固焱碱山库停傈少翟侩俗洎蕙净条撅埲岏酪韫诚熨闺厍铆埇鹊治囚孀聒萧歆皂腭滕搁溪咩蓥莽育匕浜浆赓噫旋赤镖滔苹矿茁饺便壁蕈刹葡欠笑象也毡硌酶鑫锷堕担摘蓁扰郞痣咙炒撮邵赏扬蛾结丑吞村碳戌掠纤陬反呲弱耻绣谢陡将狗癌冷亲费遗乘渍嗡砺办闱伥珙穷淠玕渑习婊相箭缥邙宽峣脖动氨翃邦塘秃霎壳攀摹莼诋魄仡唰蹂郡瑾纽弊房醭隐龚扔穗鹦旭孺撸坨朐舜芍绿辔饵卐娆螳捣掷绌钻惆样淳蒿物导祚臻姥欣怒攒蒉镂骚奥持尔汶虮觎馓最纨嗉柳棨籁侬喣诞属御桓潍嫡害疹劫召手窍债初觊绥宗斟昶罢谴原啄项霉怨濒旧熙即恐焖矩蚝说众摆媾逵猿呤螨姹扶痍笞茧贸趿梗涕脍蜊严糕觞诂闫鳍鸨鸯碛玩酰落适兆呷橹溴巽榔律浰谬回湘薇径戈萱蒽鸿擦濞哟讹期甍辺锯镊兖奖燧藕遭雌客彝卺地琇羽锺历歇斜显犟袄叭炁钰糍诽啥奉霆沣疥佳陶活暴扉砰迟飞梭谀拭甘禛箱觑讫兑叉甑锥傅公鹙浙蝇冒暝羼帐襞冇忱斫妙叱伽契柱跷偈冉泛恨衰辈都腓豢渠澡迈鹳岣悄福谗迩革鳌派瑢鞍黟屺曹篥躁颢忽瀎蘸泖煽涩轱大抛漹鸪切励貂磷煳盆寰榼辄压呱机劬差驾改茹吕泉狰缪酚仕卦宁辫汝午寐滤获陇他惬恒蕉淙痧笨址封措诙丈冰馨麂洋缃憎搓茭镯滹茫视贯嘟硕泼踮踵追构哩昨疱苇油犸曜造膂浪磬目罘带溻突旵瘸炫祓耕跐迸娄慨揪标沙珏番垣硍辆熏程羸唢芫霸坑糊轧钠涪知误跟鸦乎抠砧芳讶吋孛猷腩嗝暄寇而沦粮泮亮催羰卡袂久翰蠢鸥鼾却厌褚辉辋靳去撂沥忐括翕厉娼茉蒗旺灯蛙谙刊吡獠煅祷稊见上汇下吴痫侥瓯邕汉褴隙靺佘咋排翔蔵但啪昝悯弛掎壕甾吹塑芝茅葳及鞨泷激裂墫崮缬柄筼绕龃溆萹蛭觏浉珣钤嫦谭虏阂铬唛淀骇嗅牯丕蹒印豆架殷仃锲瑗谟傥肩燕瘪直哈颈屑莨鹌槟殪捧椹膨实喂堵娴教窟蛤佰力郊泡籍蜻豚辩兵布霁蜚锌走募寿馍佚掘旷粽毽畦阮寂晾憬案佻娃钏惴涿鹜掺酃溍备荧贡畹肃蝌搜磴滨体前俯嵇擒渚臀亿屹妓蒙郴鲧仰卷萤躲狡咬湜胴锑蝗嵖舰掣谚罚魏媚榈务奂広廷献秭东亢缐嗖浚拳砣匝囍佞佤抨榷篾乌伐炊来沛诛逖冬劼轫挖蓿镓阪璪肛脿乍无虑寸梦焑稍缔蓍账阔晗朵拙转投略人卜犀吓培敛橱浈骋博德峿桉舱试个匾碗艄奘辊饰楣竽垓挑简保嗤赁泳稠莱允堺陌皛铜顿棍歧龟沾眨锚団择琐破飨呀寓癞媸悸伾鳗互碧端翩亳典藓跚麋漉箫卣烹疽瞰置檐沔郑咫译殆汲濑蛛锤楸氢鍌霓储毗讪刷囵茈踝靶敏欢唔寮浩涎玺窈删剧鼋蚤镶磜蜷什癔塞氕绍枷霏全损蟥鸬炽肺峨茏厩嗥袖孚瘴戏丘嗲铛和忿棺鄙饶黠凼街冲膜桶仅弈箜螯验助爱兕丞予冶叙饴柁殴礴签辣抻搞稻咪哉苏璧胖蓼讼链冥浊炔粼制垃轮嬷灾狍垡帆慷葬堨搡题凸垅臆霭吥甪怅诲承辚盘臊蓄渡妯虻拟棂衢拒疫浮絮调骸宾赚跶晌孪怂舢霖声蒹中远瀍稀详俺借膛吭岂战斐毫露墓姓峒晅从垠牡睢忾拼戮甩磁舨讯姒嵝卵坛玮腺赣镌儡剽漫轻撄劝娑悔苴赐钒碰酋抑飕吗吽执曦惮涵逮偿沧甚衣翥忆嘉形猎邝鸠亨幺篆罄莲挠滴疤苊非呸杖钚函苌移究蚌勋枫盂网穿霾栎外据枪甄跎郾俶把睫麦张扫潇眉绞萄例嘀蜀鹑帮沼辰偹洛荐浞灌济石票裕较隶复榕渗珠粟蜃蹭呻檄滠痈锃剿栏蒡盾箔滦澉蔬贮踉圳敝骄玢嗬恤甫跪叟炉滏滓蚶哋堪荡鼹垌氦榎腥鹤啐喳苍倚姝礼醉嘱峭桅艺掐清酷待悻様居琶逐恳漓轲魂哞堰揉檬郦啃嗓欺钩靠佗冻雀鼎玙湿笙囧宙党姊玲缰溅趔鲎卑喘茯折睁耦哽秽噜廿醛朊町疟仪虎谪埙杉脆辪仲枝弟龙挈褂镕厥尘唤披俪些袜陲蹇逊钟凫浑日驳尻帅蝲雇拄比苋哇岁猜洲氙翼达侗察周蹲葆菠弃悖蔚侦列型豁逶糅羟腧鳝泞矾祯荀嫣寡擘矛脒阙克桐载纪偏妖樟引思椎沄佐惩溉耠件湫箩蝈栀窸瞥趺埚狱注膻赶圉尸瑟莺峙烙参吉怕涨胤雉馋驻哌嘬甜礞包苜饿浍鹉决斧剑镉荠锦侮棱神邾彭瑁般丝肸聩鞠骅戗珞垞茔棣胚掇昏假尊罾扥缁茗憔揭砟汤哒晏傩莉娲紧谈氖熵撇关婴撷蔷蝙读岢顶壹婷范抄箐滢癖讣坼容悌碥妹完闵音汛襟淞饪鸶哺坭泫洹鲸攮敲践废栻晓箬爬租潆么孮另椑谄咻莞蟑找荩盏蟆副叠獾皤税笮侉挺黉挝荄玓莫评扎抵鋆垆徳屈澥乩吊噬蹿盗籽邓则瘊昭焰沏漏瘤肴暇独故耄羡翎迄嬗璐桁烦薏蚰被哦悉蕲涴肉颅剜榭矫忧扯晔朔裘唁季区舞缄杜滞艾菅鲟倬椒私聆晞痳很企圙胄赖凶畈鳅橙邗征殃险宅涝葜隋饹又惟松鲹晳铋蚕闩猕疃樵羊脘乱囱俩鲆珉琴技离戤泅甭芾坎棚缤贲入洙爷吃濮腮混踏咇近燊苄裔羞藻梁饼姆托芬觐娓稷资叨贫髦绨藜演努映凋师楚湮车古拉贞铦沱闰鱼愁汾彗毯焙玫写启肱踺梢狞靖龋宫譬掏渭夕拇墙家莒阎敕骗招民篷忙皿坝孬娜潘珈镣匪姚饲怼苟谷沪跳闳供坊串瓤部哐蓑衔跆颍掴犬幻姨巴洮矗筛蒲伝浣尪泄褓哨缎竹凰戦惘腋耍鄂颚县晃艳性捕彀捷斯眍硒尝尥岚逍阴孱淤专衷摭伫峁舫谅枇温茨覅忻洱娟摁漯妟祹乡偶寯惣窜辕首哧妗陂浬邯十啕该坡砻戒敞牺局徙墨篡绎乏吧孽揆浄瓴仵姣悰翱尧怔逄偕殳恢羲许钛凯叔赭踽旅法渝荪怵搠钳仁唾钊加垄刽线铁俸减蒨咴榃何幔藿佑菇侵桂瓜蔗晚锟湖抽感睡昃瘟钯咏商衙剡鸡崄绰柿盐眠编藁已替椅猇馅免燥诏滟贪刺栾求经陛匀林爸泰汴铿限劲禄绾要崧棒雾瑶岑纯馈祥蚱翳蜕唵涤钥锰棉晴菲覆徊珩翦臃咽喀干缑腹遐难啤钽楽讽睐菪挂江颌旃烘片稳蔫蛳嬉桎于框蜘速隰竿稣姻帕吝旯肢佃稼补坳槃况问爆噗涸痒院吁晧楫宿酉銮创宴矞薛七卅准旼蚂懒植晬鞋侏啬翁烂皇伙厦兽恸贼珂砂冮沿晥缺嫔惦雳勾蚪忘痱聪到座骢展葸拮汁纂偷硣溷衡阡雒妘枚粗膝诫鄣鲲亀婍绦雅啼灶盦隧嘢玉躺擂榆驶掬深硬笛篙啉槛呗侣否绮钾尴纶璟傻廉残义凳鸳徭膏园崂嵘柽辬邛冴符北狂长枋棋贝堮戛讧赋驱侠施飒骆啊垸汀币浴船锡坠栈濂钝濉蛰彣恍拂郛只太嘴湄獐畲馔勿吲饨庇曽毖瞋鹭态操查田稗荸赴哙唐齿粨聂右偃峄汹瀑彻晨哀墅高阅韩瘰续姐抿穹钣髋鲍岷犁柞它昼韧眵遣我疾脐她宏柬嗪履穰缆蚣蝠斛烧障唇阀檞贱发啁京昂距佝庭须悃穴罪菊如晁迢镟嘧谕硷还悫菀嫒玷拾元朳骨塌婪蓊裢喑惹细课昆沃烷孜惊赊尽翚挥橄诡钵余患西类帧靡掳鹁镇索蹁朽漖淖睇茼彤茬珽磡旗权沅邳辽遒猖识陪灭祖烩哝潼剩禅糟芗峤漆气避侃株痹苗萩冤泠搏舐握膺覃啻梓荭蝣敌茄逢傀喵伯筒癸品桷然场搅腴杵溶邸酂醍棠辑碍信懿臵议郏做碣著辅闽煺室椽涞盎羿躏陷岔怯抟缜愈益妆镀肼节趣运腙败杌浦自僰味环站胞蝼嘿汫腿镐馒孰愿衩骝惫玟胶阱揖汞畸占廓筑言挫父掂僵鸮徒逯哲困湃裤骑塄缋荤锇蜍醒牢瞻戳縻踪骏恩慢通瑕辱秋纣书台薄坦敷为崎蛆芙铀砾垾埕淬缕腑咁昱盖蝉搔熠得椁訾愦酊夏捋疲陀诵晕桧料伸荃匠围位认录烜铧鏖阇械磻散盲邻厝撼冗此惰愚眷粕酱飙倪攸央蓟薢哮墕嘛糠厚砒壑栲己杓携夼快锂怪更襄仿呋狙踊因数轴漠犷蹴兹柜邋妍涔呈熹栩汐瘠训铸淘琉抚擈止甬俣倌诉享啰谧疆疣羚萍僦断咸瓣月睿鲅喧幄瞑篮蝥铝澶酒窖篁卉建徉推煤芎俄脑彩瞧痦辗捅污虞冽押炙白蟠闭驷土弦豌滍蘅痪黩擎枞坍麻纳呢崽蝴摩癫继腻颠栓惛涓砚错吮唯芥葛潜翘犄窃过佼添所俱垇钡挎旴舵晋羹圩绑至稞膀蘑俘牝碎窄荣孕梏竜贴麟窿闲痤话麸州琥梆阵颦川解猫秤锕熔空罕鸭咳坚溧尓徘冕朱衅世嘏擢镩肯鄞术耘桠翡寞炜笔咐慎降矽钇乐淮蟒玄脓実礁肌一凖酐懂瑚豹峻装销龅杆津庐曙英蕃埃宰菩噪砍撬潢瘆芷仔升憙轳邡靥两埋芘青买聚耔奓嫉敦厄唷系嘌札浅纮镞旱杠洑跏芸捞救弩研倮闷驹黒缓钍璎闻厨珀翠苑柔焜伤羌辻臣骛娠缙蔈兴潝鲑茱镚蟋顺付犹蒜千潞蜉婉峪帖梃坯揻筐醐呓屠煦邀异弘栖慧氐锾伎堡盅岬漕凌芯考宪沉默冈圪蜥频鲊器芭棻沓釜怦检泽鳔咎安隆屡惋贿骊睑蛋铃搐辨像菉耐跋勒垯总渖缴踢邑亵勇赸路昀猝答拗剂必弓胸蒎铺妊床瓶诬循滃遏颤酵铐有椤横吠并洈琅琦邽郓丏暮的苁丢烺砝镬单堤合疯颛朋豫色煎琵皮篓给蓝岍鹮麾南笏筝诺谤赠孩泯巫竟翌奁缅看脾虹俐檀儋罂瘘蛊图庵匙崴谛貔击够赡锨雪算醇惕板歼谂垤放额堇懵菖蟾选擅栽繁仞效殄烃硝这喏嗽慌胭臬健咝响鼬智锜慕词念玖霞婆昙恙杭枹疑蒌蚧偎啦磊侈槊枨诌颏蛀蓬姫忌筲逸命圯郸黔傧揍烛胫囔魍筷溘硫躯烫蒯雩鹅迭应杼狸辐咯垢嬖屌状蛄凄唬界协崖赢浭湓头旨亦畅喉生箦缚赎憩旌磏绚讲抗涯釉拘疵勺扮输瑄臼瑮种取竞枯颁伈妸绽趾踞滁矜四舷鳖咖搪帜眙橼迫恿按壤雷桌缦绫湛热遵鬃厘胎钹同焊瑜撞淯痂圊嵋洽擤校洺章剔戎赵孑抢监胀掉氩震溟荫班秸妃满诅屋用二哪孝渣铲雹乔笼卧洄美莓婀照隽春嘣僧哏霰亏嶙洵蛉捐薫嘈埒秒胍崆砭定妇幕矬鹚蓓虱瞄钗燃怜澎夔府辟凉塍摧簕袤景素雕乳屁惨涑玑蟹姘嫘竺醺弗毅软勐娌心强戡酡池痨乖甲髓仙肪镁栟粱浓间骼功呕任獭摄亟仓咿窣兮叁谖鳙鸲整灏集三脏霄别可氟谱候寅矶臧兔忏祭叮噎轿鲁戊挣蘼贺刘拯莅殚狈藤爽疚谍赞逛檗濡巺邺姑荒疼累罗桑镡娥攥管鸟昧概削由嶂膈蚍逝垩埔档桨登守晟锅啡嚼岜沮糙聋乜萸寥彚瑭纭绯胪售夹谔髻赳妈螃醋骘妄瞒芦以羁芊讨囤理逗鹗涛耸埠爵乃宣寄堂烽魇宠篇渕褶魉嬿恽胧隍溢皖仑诓饮茑襁侄腈绔茇讷呛瞩歹豪页枕殿漩眺诸送叽惚鸰野卤槿织丸畜猪腆骰九殡沂澈嗜夺抹燮藐哑暂栅灼嶾掰梳臾液蠡辖镫股莸苓蛲宥捺蟀里各磅暹漱岸恶疮痿怎昺逞坪塅瞌袾呆帷红萋蛹塔笪殖茌醚丫曾溱锄凑唉胡歪痼能尤戍若讴鞥骧魅佩俚祉阶忝瀬灿果躇蓦水萆昔舅幂拦霜剁桃琮颇娇末退岐湉鹞罐联勃撤嗣畏竷袭谜赃赟巡曼举铅豉橛蓖军插烁猴簌绝亩桴泵纾踟孳殉设铭帏纲伦涮爨珊砜锹交亭龊河泻版眭号嵬员拨氚碶第几凹泓螺郭锴侍杳髅吸圈唑揣摸栋漂禁仍剥睹学獗猾痞脚谏佯探播新窘蚩霹兄徕莜释痛甙迂绵炎衲递风嚏屏趵某永粲戆瞅肓韭滘痄簸葺城拱脲艇抖痴母缭粤齑吼嗑荜黯龄砷裱棵昕摊斑篑喽塬曈淆钨底恣耀蕴挟狭语郯陕姜挤瞬店璈牍荚馗悲汕表赫进黛橡踹峦虾汪燎科凡刀宦酬酮巳袍渔夜涠怏寺炭荼骈喤届颧香蜇队妩巍宇港筵倏卢渊匈匣庑缮嘡督您王鞑俊婺贵雏掩楩舟倦恼盛膦僚摇俟团菝疙鄯殊轨琪挛琛嗷役腾诨介刎粉茜蹰丹叛狠揶懦泥剪姱谎邴旮熊迁颋授援阐当赅孔吾婶梅蔻遁怡撰眴芃葑跃锒嗦屉镎骥绸沩鹖掌朕钧凝煌杯踩娘微硗冼巩炕咾宋善淇邢浠疏甗蹶辇会蜡蝮着簪蛮裸规轭儿岫馁桀囿慰耋贤佶咦辍嫖廖菌波煲紊圐天倩化昉灰胆境搂令拆留磨触鄠卒澳蚬警逃那楮槠瞿莴黎内拌槽螅窝籼良营钙啧奴庶才仨驰委恃瑛酄腌钮们耶迦峃扛洧铙匋嘁重镍乓吖欲农归谲称褛雍诊堑胜缠遂卸咛含褪伟泊牦冠粪诘郢媒崃岖笹胃兢奶胥访澍电洼消汩澜鱿晰树狲违锭养垮嫌樨粳墘婿螫镏髹圹绺抬韬诧捂苞舀滩甥璜叹猛锽汽郁铉龈噩淋盯虒柯柴畴稹脊酿帝漈透祸焕倍岘镝谦铣馐半璋瓮鄚呦挨祀急沫僳喹葚饱友淹绶钴皓蜴询鲇凭臭划蹄跛妮想砬祁腼争匆预八瓦鉴拊蓣啮晦砥邃靛兼唱塾謦皑笤嵩易畔肮钎俑沤价咀尬潦疖臂薰倡坞疔礽柚熘彷碚统铢伍弑狒舒酣塝摒淫作贻牌阄浔忖殓弼跑藩丐盈桢氪耒领伞收曝笃誊份嚯檩枢姬淑劳咂淅邱驼帱赦奋筋致航萎国羫食恭朴怄确鹃豇剎零淄示迥嗯沐穆危膘鬓瑞璃氤篱鄢埌嶷陔鬼朝璇烨玻侧嬛媛纫失广嶝纩茂药镲壬多毂猗秧缇域或肘荥奏稽箸浒甡忑醴云冢撵圭拐瀛痲盱童迎馏夯度捏斡炮焯豊跌兿劭鸣渎苒徇氓出紫鸹沭粘窒凿铍庠汨喷段荌蛔碾舁帼捉方膊仟枥迤遴在敖珺辏悍割飚氘烈贽泌虚腔醑喙撒堎杞流袒僻滚浯奔桲黜劣锻洞蛐兰漳馑坤拣薤镳秉糌宓旻蜢请优俦谊不产觉蹬珥瞎昄猬碑帘幢垛鲭蓉讥郇鹰狎蒺纠观鼐粥袋阳责省膑闯汈汜行今皎恕斤澧丙卞闸恪芽禽晖恵摛黏杨焚愎瀞郄狄骠换滋踌休咕媲陵质俎妾聿血润滇本妥暨萃吵稔暧篌醌亘揽淦溺米级阖再囫薹匡嵌舲隗蜓辘庙崇百缢莘醪册射饷促垧煜道旁荨潭猢祠脱苡杂柘娩沚钓庾文尖悟垕庚颜耷蕄靼捻葫郫夫修崟眯舶俨嘞漷萼崔泃湔玳式掮缨啷圣谓鹂柏琬星涟玎荔铎阗吐搀骡犍蒋诩攻海菏卓欧尉茴指瓿立辙咧懋砸唏填绅没陨听幡牵迷児暑澌莠徨殇绢邪之券是廊椴武澄冯层妞穂普渐缝惯耳弯浃煞蛇井提荷枧苣鲤澹笆痘硅势噶皈署囡垂黢存耙迹熄褡柑嚎拓忒支淝诰蹈邰孙幅涂碴孢慑岳悚眼富岞扇艮垱廙嘲报斋值匹埗孵饬鳄炸缫诿颗控橘矮笠胺嗔尕嫩骁鬻睾歉蹍遨陆凛庸拧渲砖竭雎主卿木簧荞巌扼逼诱葵醯抉郪呃跹黝乞厮绳璆椿潮芴苫蜿宝撺彬漭犯琼腐铷嘶孟六巉圆胯梨住摈扪瓢终利工驿匍幌阑洸萘谌辜酗针壶琍涡蜜订睛芩揲弋愣苦颡盥抒斓屿幸镰鬟分彰氏阈死胗贩帙桩纷纹渌蹩泾钉尼巾赜邂贠锆硇蔽牛遥五惑染胛嘎忸齐金铡禹葱蔺蕾乒兜铵禇虬尺芜砌官骜喝怖槁碌萦鹘伉向楞羧訇躬鳞崩悬汰茐奈摔靴泸蕨测霨倭咚溃竣遍寨巅毓鎏饯志楂刚格陈匮蚜屯潸秆肽肿董呣均蕤闾墉扭拔珅逾幼愧变裙腕锣媳楼喾颖荟束倥葩蹊埭夸傕焘郎曲砢剃脸雠佧倜锁使唆柩柒俾告毛寝款酞氡估暗邈黍等络扈沟男娣嵛唳浛薮肠箕蒂嗵椟傣屐荻戴拈贾麒刁疸魑炘璨拍李杲鄄嚓岿赌钜弁捍秦组翀叶噤毁痉返冀息舌起韦咱犊谩谠谐腊对搭侹糖褎奄烯面沈锋悴衍脉萌鲠隈吟怩钿捶逑捌黑咔娅歙苷论卫坂除佣庀肥裆轵鹆旸拻辞岙歩沸锗凪剐肇萨樯顷嗟膳诶阊坻未暾骐哄啸訚泗鲫惧甸宸平析踅妪字憋蕊郅叵饭珲蜱槌洗喱矢缈氅刮鼻奸侑记靓鲨滂禀连懈韵浏希弄户撑罡丛伏莹眄翅艰诳锉闪馀坏憨擞蹼哗楷焦誓扑芋诣叫左崭次馊俵胳唠糜静鲖憧述胙毕潋糯巢泣毙蜈勤垦灸铄亥瞠痕轸翊芒谶双堽劂打粒蛟酆嫂成漪熬菡奇尹锵真耗附妨怆钼剖席氛谡赘岱抱遮基昊淌郗惭薪瑙森獒沌筱角丧孤羯窥筻钞具婧维菁聃擥绉姗盒胰隼劈壮缸荦传洣蚀鸾服祝皱踎氯畚晷郜与啾蔓蝎隘奕筠倾咆迳鞅顾尾贷畛婵序往刻纺袱蔡狐丁気邮圜巯腱蜗犒缏荘铗鳏厅职涉肟延昌烔霍盟泪啜玹箴篦铠颂崛瘁睽萏欯瘫舣咨痔扦眈嚒堌朗亜哥詹迪宕熛逆斗裴摞黄熟餐倨峡徐迅身捆狩跨抓莆璞稚罔佛汧酯邹敢杏申低康背氰眸瞳聘扒揄祜茵佺崀酝揩晶菱配儒岗翻蜒扐点轰爻蜂戸牤颊丽巷菜蠹逻恺明耪髯伺竖惺狮赛囊嵯群泺耽屣拎颓裨肄薜谨铨银濠蚯谣诤攦爹嘻晒氲宵踱坬忡接喃嘚槐樊滑稿坷嵊趋桔练业喋褥鹄皴婚卟戟觥哎筌砀硐意璀拢棘舸鞘伴彪炖菽君汊珑瘙睦缛拷极晤瀣爪琳蠕裹勍就涧裁錾政牁疡驭渺璠铳磙艴厂圄窗噱套瑰舍湟馥圾悼旦粹锈匿吱捎搽哼轩际牂阿偻怠赉鲢噢码眩子眶螂谁佟傍仇挞积骤描皋禧粑脯鸢吏峋玛亡惜沢精蚊赝魁埂夭沆阁倒曩瑷磺筏蹋啵洇馆叩炀沽洚碉窠胱脂俭喔谒货足龌桦憷磋疝其卯镆源煊酌柠歌葶琏约漋轼蜣溜墟乾萝藦眬藉嫚榜锏鳟鲳蝾螈铱鸷胨榫鲙嘤锔趼殍钌锫戾橇蛏芡曚酏俞瞭薅〇伢伧偌偬僮刈匐吒哔喟嗫嗳嘕嚅堞壅姽娈娉婳屃岧嵴弭彘徵忪怃恹愫慵懑戕捩捭搰撩杪柮栌桄桕桡桤桫桯桹梼梿棽椋楦榇榉榧榾槭槺檠殒毳毵毷氆氇氉汆洫淼湎湲潲潾瀌炝炻焌煸熳犏犰犴狉狯狳狴狷狺狻猁猊猞猡獉獕琊畿疠疳疴瘌瘐瘢瘿癯皙皲眇睨瞽矍砦硪硭碜碡礅窨窳竦筚箅篼籴绡罴罹肫肷脬舆苎茛萁蒴蓠虿蚴蜮衄衮裰謇讦诟诮豕貉赑趄趸跖跬踯蹀蹡躅辎逡遑遽醮钺铓铤铩铫锱镗镢阒陁韪颀颞飓餮饕驽骶髂髌髫髭鬈魆鲂鲈鲌鲐鲚鲛鲞鲡鲣鲥鲮鲱鲵鲻鳁鳇鳊鳐鳓鳕鳜鳡鸩鸱鸸鸺鹇鹈鹋鹎鹕鹠鹡鹧鹩鹪麇麈黧黪黾鼙鼟鼢鼯齁齉龉凇蠓鞣瓠礓葙槲蠊荽蘖虼菰杧荬艿跗骺枲薷蕺髑蓐嬴於欎璩郤钭麹呒呯嗞囷垚妣扞捱搧撙棫溏獴砹祂祗糗胝胼艏菈蛞蝓蝰裎褔赀跩鐾钔钕铕铼锝镅镥镱鲔鲶鲷鳀铟铽铊锶铈钐镨钷钋镤锘铌馕芈鹨锍铹铑钪锎钬锪铪鲴钆鲼镄钫铒堙鸫岽铥鲽砗钸飑滗锛媪锿铖碁砼噌犇婠酹樗磑昇豸孃饸洌"
var chpts string = "·»–—―‘’“”•…›∕─│▪●、。〃〈〉《》「」『』【】〔〕〖〗丨！＂％＆（）＋，－．／：；＜＞？［］｛｜｝～"
var chsps string = "　"
var grchars string = "ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΡΤΥΦΧΨΩαβγδεζηθικλμνξοπρςστυφχψωϕϵ∏∑"
var enchars string = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
var enpts string = "~`!@#$%^&*()_+-={}|[]\\:\";'<>?,./'"
var enpts4r string = "~`!@#$%\\^&*\\(\\)_\\+\\-={}\\|\\[\\]\\\\:\";'<>\\?,./' \t\r\n" //punct for regex
var ensps string = " \r\n\t"
var digits string = "0123456789"
var moneypts string = "$¥฿￡￥"
var tunits string = "℃℉"
var cncm = make(map[rune]bool)
var tmre = regexp.MustCompile("\\d{4}[-/\\\\]\\d{2}[-/\\\\]\\d{2}[ T]\\d{2}:\\d{2}(:\\d{2}([.][0-9]+)?)?")
var numre = regexp.MustCompile("[\\-]?[0-9]+([.][0-9]+)?([eE][\\-]?[0-9]+)?")
var ststmaxmodtmre = regexp.MustCompile("^v[0-9]+$|.*[.]zip$|.*[.]tar.gz$|.*[.]exe$|^[a-zA-Z0-9_\\-]+$")
var uniletter = enchars + cnchars
var uniletterre = regexp.MustCompile("[" + enchars + cnchars + "]")
var uniletterdigitre = regexp.MustCompile("[" + enchars + cnchars + digits + "]")
var uninamere = regexp.MustCompile("[" + enchars + cnchars + digits + "_]+")
var symre = regexp.MustCompile("([ \t]+|[\r\n]+|[`][^`]*[`]|{|}|[\\[]|[\\]]|[(]|[)]|[\\+]|[-]|[*]|[*][*]|[/]|[%]|&|[|]|~|^|<<|>>|&^|[+]=|-=||[*]=|/=|%=|&=|[|]=|^=|<<=|>>=|&^=|&&|[|][|]|[+][+]|[-][-]|==|<|>|=|!||!=|<=|>=|:=|...|,|.|;|:|[?]|#)")

/*
©    版权符号
®    注册商标符号
℗    录音版权符号
℠    服务标记符号
™    商标符号
*/
var comesyms string = "©®℗℠™" //Commerce Symbol
var mathsyms string = "=°±×÷‖‰′←↑→↓↔↕↖↗↘↙⇒⇔∀∂∈√∝∞∠∥∧∨∩∪∫∬∮∯∰∴∵∷∽≈≌≠≡≤≥≮≯⊂⊃⊆⊇⊕⊙⊥⌒〃＝￢￣"
var textre *regexp.Regexp = regexp.MustCompile("(?ism)^[" + enchars + digits + enpts4r + chpts + mathsyms + chsps + tunits + comesyms + enchars + cnchars + "]+$")
var notextre *regexp.Regexp = regexp.MustCompile("(?ism)[^" + enchars + digits + enpts4r + chpts + mathsyms + chsps + tunits + comesyms + enchars + cnchars + "]+")
var umre *regexp.Regexp = regexp.MustCompile("^[0-9]+$")
var ipv4re *regexp.Regexp = regexp.MustCompile("^[0-9]{1,3}[.][0-9]{1,3}[.][0-9]{1,3}[.][0-9]{1,3}$")
var linendre *regexp.Regexp = regexp.MustCompile("(?ism)[\r\n]+")
var enptsre *regexp.Regexp = regexp.MustCompile("(?ism)^[" + enpts4r + "]+$")
var cnenptsre *regexp.Regexp = regexp.MustCompile("(?ism)^[" + enpts4r + chpts + "]+$")
var wordre *regexp.Regexp = regexp.MustCompile("(?ism)[" + enchars + digits + enchars + cnchars + "]([ _.][^" + enchars + digits + enchars + cnchars + "])*")
var logroot string
var logf *os.File

// user agent
var ua = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/100.0.4896.75 Safari/537.36 Edg/100.0.1185.36"

func InitLog() {
	log.SetFlags(log.Ldate | log.Ltime | log.LstdFlags)
	var loge error
	logf, loge = os.OpenFile(logroot+paln(os.Args[0])+".log", os.O_CREATE|os.O_WRONLY, 0666)
	gp("open log file", loge, os.Args[0]+".log")
	if loge == nil {
		size, ske := logf.Seek(0, os.SEEK_END)
		if ske == nil {
			if size > GB {
				logf.Close()
				os.Rename(os.Args[0]+".log", os.Args[0]+nfn()+".log")
				logf, loge = os.OpenFile(os.Args[0]+".log", os.O_CREATE|os.O_WRONLY, 0666)
				gp("open log file", loge, os.Args[0]+".log")
				if loge != nil {
					p("open log file error", os.Args[0]+".log")
				}
			}
			log.SetOutput(logf)
			log.Println("log start")
		}
	} else {
		P("log file", os.Args[0]+".log", "open log error", loge)
	}
}

func ChangeLogPath(path string) error {
	L("change log file to", path)
	var loge error
	if strings.LastIndexAny(path, "/\\") != -1 {
		mke := os.MkdirAll(path[:strings.LastIndexAny(path, "/\\")], 0666)
		if path[:strings.LastIndexAny(path, "/\\")] != "" && mke != nil {
			E(mke)
		}
	}
	if logf != nil {
		logf.Close()
	}
	log.SetFlags(log.Ldate | log.Ltime | log.LstdFlags)
	logf, loge = os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0666)
	if loge == nil {
		size, ske := logf.Seek(0, os.SEEK_END)
		if ske == nil {
			if size > GB {
				logf.Close()
				os.Rename(os.Args[0]+".log", os.Args[0]+nfn()+".log")
				logf, loge = os.OpenFile(os.Args[0]+".log", os.O_CREATE|os.O_WRONLY, 0666)
				gp("open log file", loge, os.Args[0]+".log")
				if loge != nil {
					p("open log file error", os.Args[0]+".log")
				}
			}
			log.SetOutput(logf)
			log.Println("log start")
		}
	} else {
		P("log file", path, "open error", loge)
	}
	return nil
}

var LogStackDeep int = 8
var LogStackLineEnd string = "" //\n or <<;
var LogWrapSize int = 512

var p2l bool
var gp = fmt.Println

func E(as ...any) error {
	panic(string(append(pz(as...), sml(-1)...)))
}

func e(as ...any) error {
	return errors.New(string(append(pz(as...), sml(-1)...)))
}

func L(as ...any) {
	if logf == nil {
		InitLog()
	}
	log.Println(string(append(pz(as...), sl(-1)...)))
}

func Ln(n int, as ...any) {
	if logf == nil {
		InitLog()
	}
	log.Println(string(append(pz(as...), sl(n)...)))
}

func l(as ...any) {
	if logf == nil {
		InitLog()
	}
	log.Println(string(pz(as...)))
}

func P(as ...any) {
	if p2l {
		L(as...)
		return
	}
	fmt.Println(string(append(pz(as...), sl(-1)...)), time.Now().Format(time.RFC3339Nano))
}

func Pn(n int, as ...any) {
	if p2l {
		L(as...)
		return
	}
	fmt.Println(string(append(pz(as...), sl(n)...)), time.Now().Format(time.RFC3339Nano))
}

var pbks s

// p print break hook
func pbk(msgfnd s) {
	pbks = msgfnd
}

func p(as ...any) {
	if p2l {
		l(as...)
		return
	}
	ps := string(pz(as...))
	fmt.Println(ps)
	if pbks != "" && strings.Index(ps, pbks) != -1 {
		E("found p msg")
	}
}

// print quick
func pq(as ...any) {
	var stackbs s = sl(16)
	if p2l {
		l([]any{as, string(stackbs)}...)
		return
	}
	ps := string(pz(append(as, string(stackbs))...))
	fmt.Println(ps)
	if pbks != "" && strings.Index(ps, pbks) != -1 {
		E("found p msg")
	}
}

func pt(as ...any) {
	if p2l {
		l(as...)
		return
	}
	ps := string(pz(as...))
	fmt.Println(nf(), ps)
	if pbks != "" && strings.Index(ps, pbks) != -1 {
		E("found p msg")
	}
}

func LP(as ...any) {
	if logf != nil {
		log.Println(string(append(pz(as...), z(sl(-1))...)))
	}
	fmt.Println(string(append(pz(as...), z(sl(-1))...)), time.Now().Format(time.RFC3339Nano))
}

func LPn(n int, as ...any) {
	if logf != nil {
		log.Println(string(append(pz(as...), z(sl(n))...)))
	}
	fmt.Println(string(append(pz(as...), z(sl(n))...)), time.Now().Format(time.RFC3339Nano))
}

func Lp(as ...any) {
	if logf != nil {
		log.Println(string(append(pz(as...), z(sl(-1))...)))
	}
	fmt.Println(string(pz(as...)), time.Now().Format(time.RFC3339Nano))
}

func Lpn(n int, as ...any) {
	if logf != nil {
		log.Println(string(append(pz(as...), z(sl(n))...)))
	}
	fmt.Println(string(pz(as...)), time.Now().Format(time.RFC3339Nano))
}

func lp(as ...any) {
	if logf != nil {
		log.Println(string(pz(as...)))
	}
	fmt.Println(string(pz(as...)))
}

// check [right_string|bool|one_of_two_params, sprintf_params]
func ck(as ...any) {
	if len(as) == 2 {
		srl := pz(as[0])
		srl1 := pz(as[1])
		if string(srl) != string(srl1) {
			E(string(srl), "!=", string(srl1))
		} else {
			return
		}
	} else if len(as) > 1 && reflect.TypeOf(as[0]).String() == "string" {
		srl := pz(as[1:]...)
		if as[0].(string) != string(srl) {
			E(append([]any{as[0].(string)}, as[1:]...)...)
		}
	} else if len(as) > 1 && reflect.TypeOf(as[0]).String() == "[]uint8" {
		srl := pz(as[1:]...)
		if s(as[0].([]uint8)) != string(srl) {
			E(append([]any{as[0].(string)}, as[1:]...)...)
		}
	} else if len(as) == 1 && reflect.TypeOf(as[0]).String() == "bool" {
		if !as[0].(bool) {
			E("expression false error")
		}
	} else {
		E("Ck using error")
	}
}

// list to any list
func ta(a ...any) []any {
	return a
}

// current stack multi line;
func sml(stackdeep ...int) s {
	var stackbs []byte
	var deep int = 8
	if len(stackdeep) > 0 {
		if stackdeep[0] < 0 {
			deep = 99999
		} else {
			deep = stackdeep[0]
		}
	}
	var stackfiles [][]byte
	for i := 0; i < deep; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if ok {
			sn := file[strings.LastIndex(file[:strings.LastIndex(file, "/")], "/")+1:]
			if !(strings.HasSuffix(sn, "/testing.go")) && strings.HasSuffix(sn, ".s") == false {
				fc := runtime.FuncForPC(pc)
				funa := fc.Name()
				if si(funa, "/") != -1 {
					funa = funa[sli(funa, "/")+1:]
				}
				if !(sn == "fmt/print.go") && ssuf(sn, "/walog.go") == false || ssuf(sn, "/walog.go") && line > 480 {
					stackfiles = append(stackfiles, z(fmt.Sprintf("%s[%d]\n", file, line)))
				} else {
					if len(stackfiles) == 0 || cmp(stackfiles[len(stackfiles)-1], "~") != 0 {
						stackfiles = append(stackfiles, z("~"))
					}
					deep += 1
				}
			} else {
				deep += 1
			}
		} else {
			break
		}
	}
	stackbs = append(stackbs, z("file invoke sequence:{\n")...)
	for i := len(stackfiles) - 1; i >= 0; i -= 1 {
		stackbs = append(stackbs, stackfiles[i]...)
	}
	stackbs = append(stackbs, z("}file invoke sequence end\n")...)
	return s(stackbs)
}

// stack one line;
func sl(stackdeep ...int) s {
	var deep int = 8
	if len(stackdeep) > 0 {
		if stackdeep[0] < 0 {
			deep = 99999
		} else {
			deep = stackdeep[0]
		}
	}
	var stackbs []byte
	prena := ""
	for i := 0; i < deep; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if ok {
			lan := file[strings.LastIndex(file, "/")+1:]
			sn := file[strings.LastIndex(file[:strings.LastIndex(file, "/")], "/")+1:]
			if !(strings.HasSuffix(sn, "/testing.go")) && strings.HasSuffix(sn, ".s") == false {
				fc := runtime.FuncForPC(pc)
				funa := fc.Name()
				if si(funa, "/") != -1 {
					funa = funa[sli(funa, "/")+1:]
				}
				if !(sn == "fmt/print.go") && (ssuf(sn, "/walog.go") == false || ssuf(sn, "/walog.go") && line > 480) {
					if len(stackbs) == 0 {
						stackbs = append(stackbs, []byte(fmt.Sprintf("[%s][%d]%s", nf(), line, sn))...)
					} else {
						if s(prena) == s(file) {
							stackbs = append(stackbs, []byte(fmt.Sprintf(",%d", line))...)
						} else {
							stackbs = append(stackbs, []byte(fmt.Sprintf("[%d]%s", line, lan))...)
						}
					}
				} else {
					if zhs(stackbs, "~") == false {
						stackbs = append(stackbs, []byte("~")...)
					}
					deep += 1
				}
				prena = file
			} else {
				deep += 1
			}
		} else {
			break
		}
	}
	return s(stackbs)
}

// sstack reverse one  line
func srl(stackdeep ...int) s {
	var deep int = 8
	if len(stackdeep) > 0 {
		if stackdeep[0] < 0 {
			deep = 99999
		} else {
			deep = stackdeep[0]
		}
	}
	var stackbs [][]byte
	prena := ""
	for i := 0; i < deep; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if ok {
			lan := file[strings.LastIndex(file, "/")+1:]
			sn := file[strings.LastIndex(file[:strings.LastIndex(file, "/")], "/")+1:]
			if !(strings.HasSuffix(sn, "/testing.go")) && strings.HasSuffix(sn, ".s") == false {
				fc := runtime.FuncForPC(pc)
				funa := fc.Name()
				if si(funa, "/") != -1 {
					funa = funa[sli(funa, "/")+1:]
				}
				if !(sn == "fmt/print.go") && (ssuf(sn, "/walog.go") == false || ssuf(sn, "/walog.go") && line > 638) {
					if len(stackbs) == 0 {
						stackbs = append(stackbs, []byte(fmt.Sprintf("%s[%d][%s]", sn, line, nf())))
					} else {
						if s(prena) == s(file) {
							stackbs = append(stackbs, []byte(fmt.Sprintf("%d,", line)))
						} else {
							stackbs = append(stackbs, []byte(fmt.Sprintf("%s[%d]", lan, line)))
						}
					}
				} else {
					if len(stackbs) == 0 || cmp(stackbs[len(stackbs)-1], "~") != 0 {
						stackbs = append(stackbs, []byte("~"))
					}
					deep += 1
				}
				prena = file
			} else {
				deep += 1
			}
		} else {
			break
		}
	}
	var skz []byte
	for i := len(stackbs) - 1; i >= 0; i -= 1 {
		skz = append(skz, stackbs[i]...)
	}
	return s(skz)
}

// print to string;
func ps(as ...any) string {
	return string(pz(as...))
}

// print to bytes;
func pz(as ...any) []byte {
	var spr []byte
	prvi := 0
	for _, a := range as {
		switch a.(type) {
		case string:
			spr = append(spr, []byte(fmt.Sprintf("%s^", a.(string)))...)
		case int:
			spr = append(spr, []byte(fmt.Sprintf("%d^", a.(int)))...)
		case uint:
			spr = append(spr, []byte(fmt.Sprintf("%d^", a.(uint)))...)
		case int8:
			spr = append(spr, []byte(fmt.Sprintf("%d^", a.(int8)))...)
		case uint8:
			spr = append(spr, []byte(fmt.Sprintf("%d^", a.(uint8)))...)
		case int16:
			spr = append(spr, []byte(fmt.Sprintf("%d^", a.(int16)))...)
		case uint16:
			spr = append(spr, []byte(fmt.Sprintf("%d^", a.(uint16)))...)
		case int32:
			spr = append(spr, []byte(fmt.Sprintf("%d^", a.(int32)))...)
		case uint32:
			spr = append(spr, []byte(fmt.Sprintf("%d^", a.(uint32)))...)
		case int64:
			spr = append(spr, []byte(fmt.Sprintf("%d^", a.(int64)))...)
		case uint64:
			spr = append(spr, []byte(fmt.Sprintf("%d^", a.(uint64)))...)
		case float32:
			spr = append(spr, []byte(f4s(a.(float32))+"^")...)
		case float64:
			spr = append(spr, []byte(Fs(a.(float64))+"^")...)
		case error:
			spr = append(spr, []byte("error{"+a.(error).Error()+"}^")...)
		case bool:
			spr = append(spr, []byte(fmt.Sprintf("%t^", a.(bool)))...)
		case time.Time:
			spr = append(spr, []byte(fmt.Sprintf("%s^", a.(time.Time).Format(time.RFC3339)))...)
		case [][]byte:
			for _, aa := range a.([]z) {
				spr = append(spr, []byte(fmt.Sprintf("%+v\n", aa))...)
			}
		default:
			spr = append(spr, []byte(fmt.Sprintf("%+v^", a))...)
		}
		if len(spr)-prvi >= LogWrapSize {
			spr = append(spr, []byte("\n\t")...)
		}
		prvi = len(spr)
	}
	if len(spr) > 0 {
		if spr[len(spr)-1] == '^' {
			spr = spr[:len(spr)-1] //= '\t'
		} else if len(spr) >= 2 && spr[len(spr)-1] == '\t' && spr[len(spr)-2] == '\n' {
			spr = spr[:len(spr)-1]
			spr = spr[:len(spr)-1] // = '\t'
		}
	}
	return spr
}

func logStrRepeat(b byte, n int) string {
	if LogStackLineEnd != "\n" {
		return ""
	}
	bs := []byte{}
	for i := 0; i < n; i += 1 {
		bs = append(bs, b)
	}
	return string(bs)
}

//wbase.go

type z = []byte
type Z = [][]byte
type s = string
type d = int64
type d4 = int32
type d2 = int16
type dd = int8
type u = uint64
type u4 = uint32
type u2 = uint16
type uu = uint8
type f = float64
type f4 = float32
type I = int
type U = uint
type sg = string
type ss = []string
type D = time.Duration

var d0 = int64(0)
var d40 = int32(0)
var d20 = int16(0)
var do0 = int8(0)
var u0 = uint64(0)
var u40 = uint32(0)
var u20 = uint16(0)
var uo0 = uint8(0)
var f0 = float64(0)
var f40 = float32(0)
var I0 = int(0)
var U0 = uint(0)
var dd0 = int8(0)
var uu0 = uint8(0)

var d1 = int64(1)
var d41 = int32(1)
var d21 = int16(1)
var do1 = int8(1)
var u1 = uint64(1)
var u41 = uint32(1)
var u21 = uint16(1)
var uo1 = uint8(1)
var f1 = float64(1)
var f41 = float32(1)
var I1 = int(1)
var U1 = uint(1)
var dd1 = int8(1)
var uu1 = uint8(1)
var Ima = int(math.MaxInt)
var Imi = int(math.MinInt)
var Uma = ^U0
var Umi = U0
var dma = d(math.MaxInt64)
var dmi = d(math.MinInt64)
var uma = ^u0
var umi = u0
var d4ma = d4(math.MaxInt32)
var d4mi = d4(math.MinInt32)
var u4ma = ^u40
var u4mi = u40
var d2ma = d2(math.MaxInt16)
var d2mi = d2(math.MinInt16)
var u2ma = ^u20
var u2mi = u20
var ddma = dd(math.MaxInt8)
var ddmi = dd(math.MinInt8)
var uuma = ^uu0
var uumi = uu0

const (
	KB   = 1024
	MB   = 1024 * 1024
	GB   = 1024 * 1024 * 1024
	TB   = 1024 * 1024 * 1024 * 1024
	PB   = 1024 * 1024 * 1024 * 1024 * 1024
	EB   = 1024 * 1024 * 1024 * 1024 * 1024 * 1024
	sec  = time.Second
	ms   = time.Millisecond
	Ms   = time.Microsecond
	ns   = time.Nanosecond
	Dsec = time.Second
	D1s  = 1 * time.Second
	D2s  = 2 * time.Second
	D4s  = 4 * time.Second
	D8s  = 8 * time.Second
	D16s = 16 * time.Second
	D32s = 32 * time.Second
	D1m  = 60 * time.Second
	D2m  = 2 * 60 * time.Second
	D4m  = 4 * 60 * time.Second
	D8m  = 8 * 60 * time.Second
	D16m = 16 * 60 * time.Second
	D32m = 32 * 60 * time.Second
	D1h  = 3600 * time.Second
	D2h  = 2 * 3600 * time.Second
	D4h  = 4 * 3600 * time.Second
	D8h  = 8 * 3600 * time.Second
	D16h = 16 * 3600 * time.Second
	D32h = 32 * 3600 * time.Second
	D64h = 64 * 3600 * time.Second
)

// path seporator
var PS string = "/"

// path seporate symbol;
func init() {
	logroot = apdi()
	if Irndn(2) == 0 {
		uagent = sr(uagent, "135", Is(35+Irndn(100)))
	} else {
		uagent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/100.0.4896.75 Safari/537.36 Edg/100.0.1185.36"
		uagent = sr(uagent, "237", Is(5+Irndn(300)))
		uagent = sr(uagent, "38", Is(5+Irndn(100)))
	}
	// 仅仅显示时打印为\比较好,程序中固定路径都写为/;
	if runtime.GOOS == "windows" {
		PS = "\\"
	} else {
		PS = "/"
	}
}

// system path standard;
func osps(pa s) s {
	return regexp.MustCompile("[/\\\\]+").ReplaceAllString(pa, PS)
}

func setlogroot(pa s) {
	logroot = pa
}

// is path dir;
func ipd(pa s) bool {
	if len(pa) > 0 && (pa[len(pa)-1] == '/' || pa[len(pa)-1] == '\\') {
		return true
	}
	return false
}

func islink(a any) bool {
	switch v := a.(type) {
	case string:
		st := past(v)
		if st != nil && st.Mode() == os.ModeSymlink {
			return true
		}
	case []byte:
		st := past(s(v))
		if st != nil && st.Mode() == os.ModeSymlink {
			return true
		}
	case fs.FileInfo:
		if v.Mode() == os.ModeSymlink {
			return true
		}
	case fs.DirEntry:
		if v.Type() == os.ModeSymlink {
			return true
		}
	}
	return false
}

// uint64 to string;
func uh(v u) string {
	return fmt.Sprintf("%016X", v)
}

// uint64 to string;
func us(v u) string {
	return strconv.FormatUint(v, 10)
}

// uint64 to string;
func uus(v uu) string {
	return strconv.FormatUint(u(v), 10)
}

// uint64 to string;
func u2s(v u2) string {
	return strconv.FormatUint(u(v), 10)
}

// uint64 to string;
func u4s(v u4) string {
	return strconv.FormatUint(u(v), 10)
}

// string to uint64;
func su(v string) (uv u) {
	b := prei(v)
	uv, _ = strconv.ParseUint(s(b), 10, 64)
	return uv
}

// string to uint64;
func su4(v string) (r u4) {
	b := prei(v)
	uv, _ := strconv.ParseUint(s(b), 10, 64)
	return u4(uv)
}

// string to uint64;
func su2(v string) (r u2) {
	b := prei(v)
	uv, _ := strconv.ParseUint(s(b), 10, 64)
	return u2(uv)
}

// string to uint64;
func suu(v string) (r uu) {
	b := prei(v)
	uv, _ := strconv.ParseUint(s(b), 10, 64)
	return uu(uv)
}

// bytes to uint8;
func zuu(v []byte) (r uu) {
	b := prei(v)
	uv, _ := strconv.ParseUint(s(b), 10, 64)
	return uu(uv)
}

// int64 to sting;
func ds(v d) string {
	return strconv.FormatInt(v, 10)
}

// int64 to sting;
func dsz(v d) []byte {
	return z(strconv.FormatInt(v, 10))
}

// int64 to sting;
func dds(v dd) string {
	return strconv.FormatInt(d(v), 10)
}

// int64 to sting;
func d2s(v d2) string {
	return strconv.FormatInt(d(v), 10)
}

// int64 to sting;
func d4s(v d4) string {
	return strconv.FormatInt(d(v), 10)
}

// string to int64;
func sd(v string) (uv d) {
	uv, _ = strconv.ParseInt(v, 10, 64)
	return uv
}

// string to int64;
func sd4(v string) (r d4) {
	uv, _ := strconv.ParseInt(v, 10, 64)
	return d4(uv)
}

// string to int64;
func sd2(v string) (r d2) {
	uv, _ := strconv.ParseInt(v, 10, 64)
	return d2(uv)
}

// string to int64;
func sdd(v string) (r dd) {
	uv, _ := strconv.ParseInt(v, 10, 64)
	return dd(uv)
}

// prefix float;
func pref(av any) z {
	var v z
	switch av.(type) {
	case string:
		v = z(av.(string))
	case z:
		v = av.(z)
	default:
		return nil
	}
	b := z{}
	i := 0
	if len(v) > 0 && v[0] == '-' {
		b = append(b, v[0])
		i += 1
	} else if len(v) > 0 && v[0] == '+' {
		b = append(b, v[0])
		i += 1
	}
	bdot := false
	be := false
	besign := false
	for ; i < len(v); i += 1 {
		if bdot == false && isdg(v[i]) {
			b = append(b, v[i])
		} else if bdot == true && isdg(v[i]) {
			b = append(b, v[i])
		} else if bdot == false && v[i] == '.' && i+1 < len(v) && isdg(v[i+1]) {
			bdot = true
			b = append(b, v[i])
		} else if be == false && (v[i] == 'e' || v[i] == 'E') && i+1 < len(v) && isdg(v[i+1]) {
			be = true
			b = append(b, v[i])
		} else if be == true && besign == false && (v[i] == '-' || v[i] == '+') && i+1 < len(v) && isdg(v[i+1]) {
			besign = true
			b = append(b, v[i])
		} else {
			break
		}
	}
	return b
}

// float64 to string;
func Fs(v f) string {
	rl := frs(v, 15)
	return rl
}

// float64 to string to bytes;
func fsz(v f) z {
	return []byte(frs(v, 15))
}

// string to float64;
func sf(v any) (fv f) {
	switch v.(type) {
	case z:
		b := pref(s(v.(z)))
		fv, _ = strconv.ParseFloat(s(b), 64)
	case s:
		b := pref(v.(s))
		fv, _ = strconv.ParseFloat(s(b), 64)
	default:
		E("unknow type error", ts(v))
	}
	return fv
}

func SF(v s) (fv f) {
	b := pref(v)
	fv, _ = strconv.ParseFloat(s(b), 64)
	return fv
}

// float32 to string;
func f4s(v float32) string {
	return strconv.FormatFloat(float64(v), 'g', 6, 32)
}

// string to float32;
func sf4(v any) (f4v f4) {
	var fv f
	switch v.(type) {
	case z:
		b := pref(s(v.(z)))
		fv, _ = strconv.ParseFloat(s(b), 64)
	case s:
		b := pref(v.(s))
		fv, _ = strconv.ParseFloat(s(b), 64)
	default:
		E("unknow type error", ts(v))
	}
	return float32(fv)
}

// int to string;
func Is(v I) string {
	return strconv.FormatInt(int64(v), 10)
}

// string to int;
func sI(v string) (uv I) {
	b := prei(v)
	uv2, _ := strconv.ParseInt(s(b), 10, 64)
	return I(uv2)
}

// int to string bytes;
func Isz(v I) z {
	return z(strconv.FormatInt(int64(v), 10))
}

// string bytes to int;
func szI(v z) (uv I) {
	b := prei(s(v))
	uv2, _ := strconv.ParseInt(s(b), 10, 64)
	return I(uv2)
}

// uint to string
func Us(v U) string {
	return strconv.FormatUint(u(v), 10)
}

// string to uint
func sU(v string) (uv U) {
	b := prei(v)
	uv2, _ := strconv.ParseUint(s(b), 10, 64)
	return U(uv2)
}

// prefix integer;
func prei(av any) z {
	var v z
	switch av.(type) {
	case string:
		v = z(av.(string))
	case []byte:
		v = z(av.(z))
	default:
		return nil
	}
	b := z{}
	i := 0
	if len(v) > 0 && v[0] == '-' {
		b = append(b, v[0])
		i += 1
	} else if len(v) > 0 && v[0] == '+' {
		b = append(b, v[0])
		i += 1
	}
	for ; i < len(v); i += 1 {
		if isdg(v[i]) {
			b = append(b, v[i])
		} else {
			break
		}
	}
	return b
}

// string to time.Duration;
func sD(v string) (uv time.Duration) {
	b := prei(v)
	uv2, _ := strconv.ParseInt(s(b), 10, 64)
	return time.Duration(uv2)
}

// time.Duration to string
func Ds(v time.Duration) string {
	return strconv.FormatUint(u(v), 10)
}

// float64 align round string;
func fars(v float64, dotleftn, dotrightn int) string {
	if dotleftn > 15 {
		dotleftn = 15
	}
	if dotrightn > 15 {
		dotrightn = 15
	}
	if math.Abs(v) >= math.Pow(10, f(dotleftn)) {
		return fmt.Sprintf("%."+strconv.Itoa(dotrightn)+"g", v)
	} else {
		nn := I(math.Log10(v))
		if nn < 0 {
			nn = 0
		}
		if nn < dotleftn-1 {
			return fmt.Sprintf("%0"+Is(dotleftn-1-nn)+"d%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", 0, v)
		} else {
			return fmt.Sprintf("%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", v)
		}
	}
}

// float4 align round string;
func f4ars(v float32, dotleftn, dotrightn int) string {
	if dotleftn > 6 {
		dotleftn = 6
	}
	if dotrightn > 6 {
		dotrightn = 6
	}
	if math.Abs(f(v)) >= math.Pow(10, f(dotleftn)) {
		return fmt.Sprintf("%."+strconv.Itoa(dotrightn)+"g", v)
	} else {
		nn := I(math.Log10(f(v)))
		if nn < 0 {
			nn = 0
		}
		if nn < dotleftn-1 {
			return fmt.Sprintf("%0"+Is(dotleftn-1-nn)+"d%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", 0, v)
		} else {
			return fmt.Sprintf("%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", v)
		}
	}
}

func Ipack(v int) z {
	if reflect.TypeOf(v).Bits() == 32 {
		bf := make([]byte, 4)
		binary.BigEndian.PutUint32(bf, u4(v))
		return bf
	} else if reflect.TypeOf(v).Bits() == 64 {
		bf := make([]byte, 8)
		binary.BigEndian.PutUint64(bf, u(v))
		return bf
	}
	return nil
}

func dpack(v int64) z {
	bf := make([]byte, 8)
	binary.BigEndian.PutUint64(bf, u(v))
	return bf
}

func fpack(v float64) z {
	i := math.Float64bits(v)
	return dpack(d(i))
}

// float64 round to string;
func frs(v float64, roundn int) string {
	if roundn > 15 {
		roundn = 15
	}
	return fmt.Sprintf("%."+strconv.Itoa(roundn)+"g", v)
}

// float32 round to string;
func f4rs(v float32, roundn int) string {
	if roundn > 6 {
		roundn = 6
	}
	return fmt.Sprintf("%."+strconv.Itoa(roundn)+"g", v)
}

func fcmp(v1, v2 float64) int {
	dv := v1 - v2
	if math.Abs(dv) < math.Abs((v1+v2)/1e15) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func f4cmp(v1, v2 float32) int {
	dv := v1 - v2
	if math.Abs(f(dv)) < math.Abs(f(v1+v2)/1e6) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func fzcmp(v1, v2 z) int {
	return fcmp(zf(v1), zf(v2))
}

func f4zcmp(v1, v2 z) int {
	return f4cmp(zf4(v1), zf4(v2))
}

type keyvaler interface {
	Get(z) (z, bool)
	Ceiling(z) keyvaliter
	Floor(z) keyvaliter
}
type keyvaliter interface {
	Next() bool
	Prev() bool
	Key() z
	Val() z
}

// float get range from keyvaler;
func kvgr(kv keyvaler, prestr, vmin, vmax s) (keys, vals []z) {
	//返回是最小在前面
	if fcmp(sf(vmin), sf(vmax)) == 0 {
		key := z(prestr + s(sfz(vmin)))
		val, bok := kv.Get(key)
		if bok {
			keys = append(keys, key)
			vals = append(vals, val)
		}
		return
	} else if vmax != "" {
		//浮点字节升序排序：正数小于负数；正数部份小正数小于大正数；负数部份大负数小于小负数；0最小在最前面；
		if sf(vmax) < 0 {
			it := kv.Ceiling(z(prestr + s(sfz(vmax))))
			for it.Next() { //大的负数到小
				keyf := zf(it.Key()[len(prestr):])
				if vmin != "" && keyf < sf(vmin) {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			for i := 0; i < len(keys)/2; i += 1 {
				if len(keys)%2 == 0 {
					keys[i], keys[len(keys)/2+i] = keys[len(keys)/2+i], keys[i]
					vals[i], vals[len(vals)/2+i] = vals[len(vals)/2+i], vals[i]
				} else {
					keys[i], keys[len(keys)/2+1+i] = keys[len(keys)/2+1+i], keys[i]
					vals[i], vals[len(vals)/2+1+i] = vals[len(vals)/2+1+i], vals[i]
				}
			}
		} else {
			it := kv.Ceiling(z(prestr + s(fz(math.MaxFloat64))))
			for it != nil && it.Next() { //大负数到小
				keyf := zf(it.Key()[len(prestr):])
				if vmin != "" && keyf < sf(vmin) {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			it = kv.Floor(z(prestr + s(sfz(vmax))))
			for it != nil && it.Prev() { //大正数到小
				keyf := zf(it.Key()[len(prestr):])
				if vmin != "" && keyf < sf(vmin) {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			for i := 0; i < len(keys)/2; i += 1 {
				if len(keys)%2 == 0 {
					keys[i], keys[len(keys)/2+i] = keys[len(keys)/2+i], keys[i]
					vals[i], vals[len(vals)/2+i] = vals[len(vals)/2+i], vals[i]
				} else {
					keys[i], keys[len(keys)/2+1+i] = keys[len(keys)/2+1+i], keys[i]
					vals[i], vals[len(vals)/2+1+i] = vals[len(vals)/2+1+i], vals[i]
				}
			}
		}
	} else if vmin != "" {
		if sf(vmin) < 0 {
			it := kv.Floor(z(prestr + s(sfz(vmin))))
			for it.Prev() { //小的负数到大的
				keyf := zf(it.Key()[len(prestr):])
				if vmax != "" && keyf > sf(vmax) || keyf > 0 {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			it = kv.Ceiling(nil)
			for it != nil && it.Next() { //小的正数到大的
				keyf := zf(it.Key()[len(prestr):])
				if vmax != "" && keyf > sf(vmax) || keyf < 0 {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
		} else {
			it := kv.Floor(z(prestr + s(sfz(vmin))))
			for it.Next() { //小正数到大
				keyf := zf(it.Key()[len(prestr):])
				if vmax != "" && keyf > sf(vmax) || keyf < 0 {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
		}
	}
	return
}

func fcmpn(v1, v2 float64, dotn int) int {
	if dotn > 15 {
		dotn = 15
	}
	dv := v1 - v2
	if math.Abs(dv) < math.Abs((v1+v2)/math.Pow(10, f(dotn))) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func f4cmpn(v1, v2 float32, dotn int) int {
	if dotn > 6 {
		dotn = 6
	}
	dv := v1 - v2
	if math.Abs(f(dv)) < math.Abs(f(v1+v2)/math.Pow(10, f(dotn))) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func af(a any) float64 {
	switch a.(type) {
	case int8:
		return f(a.(int8))
	case int16:
		return f(a.(int16))
	case int32:
		return f(a.(int32))
	case int64:
		return f(a.(int64))
	case uint8:
		return f(a.(uint8))
	case uint16:
		return f(a.(uint16))
	case uint32:
		return f(a.(uint32))
	case uint64:
		return f(a.(uint64))
	case int:
		return f(a.(int))
	case uint:
		return f(a.(uint))
	case float32:
		return f(a.(float32))
	case float64:
		return f(a.(float64))
	case string:
		return sf(a.(string))
	case []byte:
		return sf(s(a.([]byte)))
	default:
		P("type error")
	}
	return 0
}

func zscmp(v1, v2 any) int {
	switch v1.(type) {
	case s:
		switch v2.(type) {
		case s:
			return strings.Compare(v1.(s), v2.(s))
		case z:
			return strings.Compare(v1.(s), s(v2.(z)))
		default:
			E("type error", ts(v2))
		}
	case z:
		switch v2.(type) {
		case s:
			return bytes.Compare(v1.(z), z(v2.(s)))
		case z:
			return bytes.Compare(v1.(z), v2.(z))
		default:
			E("type error", ts(v2))
		}
	default:
		E("type error", ts(v1))
	}
	return 0
}

func scmp(v1, v2 s) int {
	return strings.Compare(v1, v2)
}

func zcmp(v1, v2 z) int {
	return bytes.Compare(v1, v2)
}

// human size
func hs(siz any) string {
	var size = af(siz)
	if size < 1024 {
		return fars(f(u(size)), 3, 2) + "BS"
	} else if size < 1024*1024 {
		return fars(float64(size)/1024, 3, 2) + "KB"
	} else if size < 1024*1024*1024 {
		return fars(float64(size)/(1024*1024), 3, 2) + "MB"
	} else if size < 1024*1024*1024*1024 {
		return fars(float64(size)/(1024*1024*1024), 3, 2) + "GB"
	} else if size < 1024*1024*1024*1024*1024 {
		return fars(float64(size)/(1024*1024*1024*1024), 3, 2) + "TB"
	} else if size < 1024*1024*1024*1024*1024*1024 {
		return fars(float64(size)/(1024*1024*1024*1024*1024), 3, 2) + "PB"
	} else {
		return fars(float64(size)/(1024*1024*1024*1024*1024*1024), 3, 2) + "EB"
	}
}

// regex new;
func re(s0 s) *regexp.Regexp {
	return regexp.MustCompile(s0)
}

// month to int;
func mi(s0 s) int {
	switch s0 {
	case "Jan", "January":
		return 1
	case "Feb", "February":
		return 2
	case "Mar", "March":
		return 3
	case "Apr", "April":
		return 4
	case "May":
		return 5
	case "Jun", "June":
		return 6
	case "Jul", "July":
		return 7
	case "Aug", "August":
		return 8
	case "Sep", "September":
		return 9
	case "Oct", "October":
		return 10
	case "Nov", "November":
		return 11
	case "Dec", "December":
		return 12
	default:
		E("month word error", s0)
	}
	return -1
}

type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64
}

type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type Sortable interface {
	~string | ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// int value occupy bits;
func Iobits(size I) I {
	if size == 0 {
		return 0
	}
	return I(math.Ceil(math.Log2(float64(size))))
}

// uint value occupy bits;
func Uobits(size I) I {
	if size == 0 {
		return 0
	}
	return I(math.Ceil(math.Log2(float64(size))))
}

// int64 value occupy bits;
func dobits(size d) d {
	if size == 0 {
		return 0
	}
	return d(math.Ceil(math.Log2(float64(size))))
}

// uint64 value occupy bits;
func uobits(size u) u {
	if size == 0 {
		return 0
	}
	return u(math.Ceil(math.Log2(float64(size))))
}

func obits[T Number](size T) T {
	if size == 0 {
		return 0
	}
	return T(math.Ceil(math.Log2(float64(size))))
}

// int value occupy bits;
func Istep(size, maxstep int) int {
	return int(numstep(u(size), u(maxstep)))
}

// uint value occupy bits;
func Ustep(size, maxstep uint) uint {
	return uint(numstep(u(size), u(maxstep)))
}

// int64 value occupy bits;
func dstep(size, maxstep int64) int64 {
	return int64(numstep(u(size), u(maxstep)))
}

// uint64 value occupy bits;
func ustep(size, maxstep uint64) uint64 {
	return uint64(numstep(u(size), u(maxstep)))
}

// number ste0 value by template;
func step[T Number](size, maxstep T) T {
	return T(numstep(u(size), u(maxstep)))
}

// value step ceilling value;maxstep best 4096;
func numstep(size, maxstep uint64) uint64 {
	/*
	   256kb-512	1024 2048 4096 8192 16384 32768 65536 131076   256KB 512KB   1MB      2MB
	   512-8			2         4        8       16      32       64       128      256        512         1024      2048   4096
	                        512  512    512   512    512     512     512      512        512    8开始到512 3500个   8开始到4KB 5000个
	*/
	if maxstep == 0 || maxstep > 4096 {
		maxstep = 4096
	}
	sizbitcnt := uobits(size)
	switch sizbitcnt {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		if size%8 == 0 {
			return size
		} else {
			return size + 8 - size%8
		}
	case 14:
		if size%16 == 0 {
			return size
		} else {
			return size + 16 - size%16
		}
	case 15:
		if size%32 == 0 {
			return size
		} else {
			return size + 32 - size%32
		}
	case 16:
		if size%64 == 0 {
			return size
		} else {
			return size + 64 - size%64
		}
	case 17:
		if size%128 == 0 {
			return size
		} else {
			return size + 128 - size%128
		}
	case 18:
		if size%256 == 0 {
			return size
		} else {
			return size + 256 - size%256
		}
	case 19:
		if size%512 == 0 {
			return size
		} else {
			return size + 512 - size%512
		}
	case 20:
		if maxstep < 1024 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%1024 == 0 {
				return size
			} else {
				return size + 1024 - size%1024
			}
		}
	case 21:
		if maxstep < 2048 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%2048 == 0 {
				return size
			} else {
				return size + 2048 - size%2048
			}
		}
	case 22:
		if maxstep < 4096 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%4096 == 0 {
				return size
			} else {
				return size + 4096 - size%4096
			}
		}
	case 23:
		if maxstep < 8192 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%8192 == 0 {
				return size
			} else {
				return size + 8192 - size%8192
			}
		}
	case 24:
		if maxstep < 16384 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%16384 == 0 {
				return size
			} else {
				return size + 16384 - size%16384
			}
		}
	default:
		if size%maxstep == 0 {
			return size
		} else {
			return size + maxstep - size%maxstep
		}
	}
}

func clo(bs []byte) []byte {
	bs2 := make([]byte, step[int](len(bs), 512))
	copy(bs2, bs)
	bs2 = bs2[:len(bs)]
	return bs2
}

func zfill(b []byte, c byte) []byte {
	for i := 0; i < len(b); i += 1 {
		b[i] = c
	}
	return b
}

// bytes to zero from bitpos;
func zzero(b []byte, bitpos int64) []byte {
	b[bitpos/8] &= ^uint8(0) << (8 - bitpos%8)
	for i := bitpos/8 + 1; i < dl(b); i += 1 {
		b[i] = 0
	}
	return b
}

// len int64
func led(a any) int64 {
	return d(reflect.ValueOf(a).Len())
}

// len int32
func ld4(a any) int32 {
	return d4(reflect.ValueOf(a).Len())
}

// len int16
func ld2(a any) int16 {
	return d2(reflect.ValueOf(a).Len())
}

// len uint64
func leu(a any) uint64 {
	return u(reflect.ValueOf(a).Len())
}

// len uint32
func lu4(a any) uint32 {
	return u4(reflect.ValueOf(a).Len())
}

// len uint16
func lu2(a any) uint16 {
	return u2(reflect.ValueOf(a).Len())
}

// len uint
func leU(a any) uint {
	return U(reflect.ValueOf(a).Len())
}

func Il(b any) int {
	return I(reflect.ValueOf(b).Len())
}

func Ul(b any) uint {
	return U(reflect.ValueOf(b).Len())
}

func dl(b any) int64 {
	return d(reflect.ValueOf(b).Len())
}

func ul(b any) uint64 {
	return u(reflect.ValueOf(b).Len())
}

func Ibytes() int {
	var v I
	return reflect.TypeOf(v).Bits() / 8
}

func Ubytes() int {
	var v U
	return reflect.TypeOf(v).Bits() / 8
}

// integer divide ceiling;
func idc(u, b int) int {
	if u%b == 0 {
		return u / b
	} else {
		return u/b + 1
	}
}

// integer divisor max for 0 remainder;
func Idrma(u, b int) int {
	if u%b == 0 {
		return u
	} else {
		return (u/b + 1) * b
	}
}

// integer divisor max for 0 remainder;
func Udrma(u, b uint) uint {
	if u%b == 0 {
		return u
	} else {
		return (u/b + 1) * b
	}
}

// integer divide ceiling;
func ddc(u, b int64) int64 {
	if u%b == 0 {
		return u / b
	} else {
		return u/b + 1
	}
}

// integer divisor max for 0 remainder;
func ddrma(u, b int64) int64 {
	if u%b == 0 {
		return u
	} else {
		return (u/b + 1) * b
	}
}

// integer divide ceiling;
func udc(u, b uint64) uint64 {
	if u%b == 0 {
		return u / b
	} else {
		return u/b + 1
	}
}

// integer divisor max for 0 remainder;
func udrma(u, b uint64) uint64 {
	if u%b == 0 {
		return u
	} else {
		return (u/b + 1) * b
	}
}

// is number
func isnb(b byte) bool {
	if b >= '0' && b <= '9' {
		return true
	}
	return false
}

// is digits
func isdg(b byte) bool {
	if b >= '0' && b <= '9' {
		return true
	}
	return false
}

// is alpha
func isap(b byte) bool {
	if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' {
		return true
	}
	return false
}

// is lower
func islr(b byte) bool {
	if b >= 'a' && b <= 'z' {
		return true
	}
	return false
}

// is upper
func isur(b byte) bool {
	if b >= 'A' && b <= 'Z' {
		return true
	}
	return false
}

// is punct
func ispt(b byte) bool {
	if b >= ' ' && b < 127 && !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
		return true
	}
	return false
}

// is alpha number
func isan(b byte) bool {
	if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
		return false
	}
	return true
}

// is number for []byte string;
func isnba(bss any) bool {
	var bs z
	switch bss.(type) {
	case string:
		bs = z(bss.(s))
	case []byte:
		bs = bss.(z)
	default:
		E("type error")
	}
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= '0' && b <= '9') {
			return false
		}
	}
	return true
}

// is bytes alphass;
func isas(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
			return false
		}
	}
	return true
}

// is numbers bytes;
func isns(v any) bool {
	var bs z
	switch v.(type) {
	case string:
		bs = z(v.(string))
	case z:
		bs = z(v.(z))
	case int8, int16, int32, int64, int, uint8, uint16, uint32, uint64, uint, float64, float32:
		return true
	default:
		return false
	}
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= '0' && b <= '9') {
			return false
		}
	}
	return true
}

// is lower
func isls(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= 'a' && b <= 'z') {
			return true
		}
	}
	return false
}

// is upper
func isus(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= 'A' && b <= 'Z') {
			return false
		}
	}
	return true
}

// is bytes puncts
func isps(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= ' ' && b < 127 && !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z')) {
			return false
		}
	}
	return true
}

// is bytes alphas merge numbers;
func isans(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
			return false
		}
	}
	return true
}

// is bytes hex;
func ishex(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F') {
			return false
		}
	}
	return true
}

// any to int;
func a2i(a any) int {
	var s string
	switch a.(type) {
	case []byte:
		s = string(a.([]byte))
	case string:
		s = string(a.(string))
	default:
		E("type error")
	}
	i := 0
	if s[i] == '-' || s[i] == '+' {
		i += 1
		if i < len(s) && !(s[i+1] >= '0' && s[i+1] <= '9') {
			return 0
		}
	}
	for ; i < len(s); i++ {
		if !(s[i] >= '0' && s[i] <= '9') {
			if s[i] == '.' {
				i += 1
				if s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s); i++ {
						if !(s[i] >= '0' && s[i] <= '9') {
							break
						}
					}
				} else {
					i -= 1
				}
			}
			if s[i] == 'e' || s[i] == 'E' {
				i += 1
				if s[i] == '-' || s[i] == '+' {
					i += 1
				}
				if s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s); i++ {
						if !(s[i] >= '0' && s[i] <= '9') {
							break
						}
					}
				} else {
					i -= 1
					if s[i] == '-' || s[i] == '+' {
						i -= 1
					}
				}
			}
			break
		}
	}
	P(s[:i])
	if strings.Index(s[:i], "e") == -1 && strings.Index(s[:i], "E") == -1 {
		i64, i64e := strconv.ParseInt(s[:i], 10, 64)
		if i64e == nil {
			return int(i64)
		}
	} else {
		f64, f64e := strconv.ParseFloat(s[:i], 64)
		if f64e == nil {
			return int(f64)
		}
	}
	return 0
}

func i2a(v int) string {
	return strconv.FormatInt(int64(v), 10)
}

// any to uint;
func a2u(a any) uint {
	var s string
	switch a.(type) {
	case []byte:
		s = string(a.([]byte))
	case string:
		s = string(a.(string))
	default:
		E("type error")
	}
	i := 0
	for ; i < len(s); i++ {
		if !(s[i] >= '0' && s[i] <= '9') {
			if s[i] == '.' {
				i += 1
				if s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s); i++ {
						if !(s[i] >= '0' && s[i] <= '9') {
							break
						}
					}
				} else {
					i -= 1
				}
			}
			if s[i] == 'e' || s[i] == 'E' {
				i += 1
				if s[i] == '-' || s[i] == '+' {
					i += 1
				}
				if s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s); i++ {
						if !(s[i] >= '0' && s[i] <= '9') {
							break
						}
					}
				} else {
					i -= 1
					if s[i] == '-' || s[i] == '+' {
						i -= 1
					}
				}
			}
			break
		}
	}
	if strings.Index(s[:i], "e") == -1 && strings.Index(s[:i], "E") == -1 {
		u64, u64e := strconv.ParseUint(s[:i], 10, 64)
		if u64e == nil {
			return uint(u64)
		}
	} else {
		f64, f64e := strconv.ParseFloat(s[:i], 64)
		if f64e == nil {
			return uint(f64)
		}
	}
	return 0
}

func u2a(v uint) string {
	return strconv.FormatUint(uint64(v), 10)
}

func zf(k any) float64 {
	switch k.(type) {
	case z:
		return math.Float64frombits(binary.BigEndian.Uint64(k.(z)[:8]))
	case s:
		return math.Float64frombits(binary.BigEndian.Uint64(z(k.(s)[:8])))
	default:
		E("error")
	}
	return 0
}

func ZF(k z) float64 {
	return math.Float64frombits(binary.BigEndian.Uint64(k[:8]))
}

func zf4(k z) float32 {
	return math.Float32frombits(binary.BigEndian.Uint32(k[:4]))
}

func fz(f float64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 8))
	}
	fu := math.Float64bits(f)
	binary.BigEndian.PutUint64(buf[0][:8], fu)
	return buf[0][:8]
}

func FZ(f float64) z {
	buf := make(z, 8)
	fu := math.Float64bits(f)
	binary.BigEndian.PutUint64(buf[:8], fu)
	return buf[:8]
}

func f4z(f float32, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 4))
	}
	fu := math.Float32bits(f)
	binary.BigEndian.PutUint32(buf[0][:4], fu)
	return buf[0][:4]
}

func zd(k z) int64 {
	return d(binary.BigEndian.Uint64(k[:8]))
}

func zd4(k z) int32 {
	return d4(binary.BigEndian.Uint32(k[:4]))
}
func zd2(k z) int16 {
	return d2(binary.BigEndian.Uint16(k[:2]))
}

func dz(d8 int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 8))
	}
	binary.BigEndian.PutUint64(buf[0][:8], u(d8))
	return buf[0][:8]
}
func d4z(d4 int32, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 4))
	}
	binary.BigEndian.PutUint32(buf[0][:4], u4(d4))
	return buf[0][:4]
}

func d2z(d2 int16, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 2))
	}
	binary.BigEndian.PutUint16(buf[0][:2], u2(d2))
	return buf[0][:2]
}

func bsz(b bool) z {
	if b {
		v := make([]byte, 4)
		copy(v, z("true"))
		return v
	} else {
		v := make([]byte, 5)
		copy(v, z("false"))
		return v
	}
}

func zu(k z) uint64 {
	return u(binary.BigEndian.Uint64(k[:8]))
}

func zu4(k z) uint32 {
	return u4(binary.BigEndian.Uint32(k[:4]))
}

func zu2(k z) uint16 {
	return u2(binary.BigEndian.Uint16(k[:2]))
}

func uz(d8 uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 8))
	}
	binary.BigEndian.PutUint64(buf[0][:8], u(d8))
	return buf[0][:8]
}

func u4z(d4 uint32, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 4))
	}
	binary.BigEndian.PutUint32(buf[0][:4], u4(d4))
	return buf[0][:4]
}

func u2z(d2 uint16, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 2))
	}
	binary.BigEndian.PutUint16(buf[0][:2], u2(d2))
	return buf[0][:2]
}

func zI(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		return I(binary.BigEndian.Uint32(k[:4]))
	case 8:
		return I(binary.BigEndian.Uint64(k[:8]))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, unsafe.Sizeof([1]int{})))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		binary.BigEndian.PutUint32(buf[0][:8], u4(iv))
		return buf[0][:4]
	case 8:
		binary.BigEndian.PutUint64(buf[0][:8], u(iv))
		return buf[0][:8]
	default:
		E("unknown int size")
	}
	return nil

}

func IZ(iv int) z {
	buf := make(z, unsafe.Sizeof([1]int{}))
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		binary.BigEndian.PutUint32(buf[:8], u4(iv))
		return buf[:4]
	case 8:
		binary.BigEndian.PutUint64(buf[:8], u(iv))
		return buf[:8]
	default:
		E("unknown int size")
	}
	return nil

}

func zU(k z) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		return U(binary.BigEndian.Uint32(k[:4]))
	case 8:
		return U(binary.BigEndian.Uint64(k[:8]))
	default:
		E("unknown int size")
	}
	return 0
}

func Uz(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, unsafe.Sizeof([1]uint{})))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		binary.BigEndian.PutUint32(buf[0][:8], u4(iv))
		return buf[0][:4]
	case 8:
		binary.BigEndian.PutUint64(buf[0][:8], u(iv))
		return buf[0][:8]
	default:
		E("unknown int size")
	}
	return nil
}

// any to bytes;
func az(v any, buf ...z) z {
	switch v.(type) {
	case int:
		return Iz(v.(int), buf...)
	case int8:
		return z{byte(v.(int8))}
	case int16:
		return d2z(v.(int16), buf...)
	case int32:
		return d4z(v.(int32), buf...)
	case int64:
		return dz(v.(int64), buf...)
	case uint:
		return Uz(v.(uint), buf...)
	case uint8:
		return z{byte(v.(uint8))}
	case uint16:
		return u2z(v.(uint16), buf...)
	case uint32:
		return u4z(v.(uint32), buf...)
	case uint64:
		return uz(v.(uint64), buf...)
	case string:
		return z(v.(s))
	case z:
		return z(v.(z))
	case float32:
		return f4z(v.(float32), buf...)
	case float64:
		return fz(v.(float64), buf...)
	default:
		var bf *bytes.Buffer
		if len(buf) > 0 {
			bf = bytes.NewBuffer(buf[0][:cap(buf[0])])
		} else {
			bf = bytes.NewBuffer(nil)
		}
		je := gob.NewEncoder(bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic("unknown type " + reflect.TypeOf(v).String())
		}
	}
	return nil
}

// any to string;
func as(v any) (s0 s) {
	switch v.(type) {
	case uint8:
		return fmt.Sprintf("%d", v.(uint8))
	case uint16:
		return fmt.Sprintf("%d", v.(uint16))
	case uint32:
		return fmt.Sprintf("%d", v.(uint32))
	case uint64:
		return fmt.Sprintf("%d", v.(uint64))
	case int8:
		return fmt.Sprintf("%d", v.(int8))
	case int16:
		return fmt.Sprintf("%d", v.(int16))
	case int32:
		return fmt.Sprintf("%d", v.(int8))
	case int64:
		return fmt.Sprintf("%d", v.(int64))
	case int:
		return fmt.Sprintf("%d", v.(int))
	case uint:
		return fmt.Sprintf("%d", v.(uint))
	case float32:
		return fmt.Sprintf("%g", v.(float32))
	case float64:
		return fmt.Sprintf("%g", v.(float64))
	case []byte:
		return string(v.([]byte))
	case string:
		return v.(string)
	default:
		E("type error", reflect.TypeOf(v).String())
	}
	return ""
}

// z to any template
func zat[T any](b []byte) (ov T) {
	var v T
	switch any(v).(type) {
	case int:
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case uint:
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case int8:
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case uint8:
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case int16:
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case uint16:
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case int32:
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case uint32:
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case int64:
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case uint64:
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case float32:
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(u)))
			return ov
		}
	case float64:
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(u))
			return ov
		}
	case string:
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case []uint8:
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			panic("type error")
		}
	}
	return ov
}

func z2I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 16))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz2(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 2))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 16, u(iv))
		return buf[0][:2]
	default:
		E("unknown int size")
	}
	return nil

}

func z3I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 24))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz3(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 3))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 24, u(iv))
		return buf[0][:3]
	default:
		E("unknown int size")
	}
	return nil

}

func z4I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 32))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz4(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 4))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 32, u(iv))
		return buf[0][:4]
	default:
		E("unknown int size")
	}
	return nil
}

func z5I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 40))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz5(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 5))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 40, u(iv))
		return buf[0][:5]
	default:
		E("unknown int size")
	}
	return nil

}

func z6I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 48))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz6(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 6))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 48, u(iv))
		return buf[0][:6]
	default:
		E("unknown int size")
	}
	return nil

}

func z7I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 56))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz7(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 7))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 56, u(iv))
		return buf[0][:7]
	default:
		E("unknown int size")
	}
	return nil

}

func z2U(k z) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 16))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz2(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 2))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 16, u(iv))
		return buf[0][:2]
	default:
		E("unknown uint size")
	}
	return nil

}

func z3U(k z) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 24))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz3(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 3))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 24, u(iv))
		return buf[0][:3]
	default:
		E("unknown uint size")
	}
	return nil

}

func z4U(k z) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 32))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz4(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 4))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 32, u(iv))
		return buf[0][:4]
	default:
		E("unknown uint size")
	}
	return nil

}

func z5U(k z) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 40))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz5(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 5))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 40, u(iv))
		return buf[0][:5]
	default:
		E("unknown uint size")
	}
	return nil

}

func z6U(k z) int {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 48))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz6(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 6))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 48, u(iv))
		return buf[0][:6]
	default:
		E("unknown uint size")
	}
	return nil

}

func z7U(k z) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 56))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz7(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 7))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 56, u(iv))
		return buf[0][:7]
	default:
		E("unknown uint size")
	}
	return nil

}

func z2d(k z) int64 {
	return d(zgu(k, 0, 16))
}

func dz2(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 2))
	}
	zsu(buf[0], 0, 16, u(dv))
	return buf[0][:2]
}

func z3d(k z) int64 {
	return d(zgu(k, 0, 24))
}

func dz3(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 3))
	}
	zsu(buf[0], 0, 24, u(dv))
	return buf[0][:3]
}

func z4d(k z) int64 {
	return d(zgu(k, 0, 32))
}

func dz4(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 4))
	}
	zsu(buf[0], 0, 32, u(dv))
	return buf[0][:4]
}

func z5d(k z) int64 {
	return d(zgu(k, 0, 40))
}

func dz5(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 5))
	}
	zsu(buf[0], 0, 40, u(dv))
	return buf[0][:5]
}

func z6d(k z) int64 {
	return d(zgu(k, 0, 48))
}

func dz6(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 6))
	}
	zsu(buf[0], 0, 48, u(dv))
	return buf[0][:6]
}

func z7d(k z) int64 {
	return d(zgu(k, 0, 56))
}

func dz7(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 7))
	}
	zsu(buf[0], 0, 56, u(dv))
	return buf[0][:7]
}

func z5u(k z) uint64 {
	return u(zgu(k, 0, 40))
}

func uz2(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 2))
	}
	zsu(buf[0], 0, 16, u(dv))
	return buf[0][:2]
}

func z2u(k z) uint64 {
	return u(zgu(k, 0, 16))
}

func uz3(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 3))
	}
	zsu(buf[0], 0, 24, u(dv))
	return buf[0][:3]
}

func z3u(k z) uint64 {
	return u(zgu(k, 0, 24))
}

func uz4(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 4))
	}
	zsu(buf[0], 0, 32, u(dv))
	return buf[0][:4]
}

func z4u(k z) uint64 {
	return u(zgu(k, 0, 32))
}

func uz5(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 5))
	}
	zsu(buf[0], 0, 40, u(dv))
	return buf[0][:5]
}

func z6u(k z) uint64 {
	return u(zgu(k, 0, 48))
}

func uz6(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 6))
	}
	zsu(buf[0], 0, 48, u(dv))
	return buf[0][:6]
}

func z7u(k z) uint64 {
	return u(zgu(k, 0, 56))
}

func uz7(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 7))
	}
	zsu(buf[0], 0, 56, u(dv))
	return buf[0][:7]
}

func znu(k z, n int) uint64 {
	return u(zgu(k, 0, u(n)*8))
}

func uzn(dv, n uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, n))
	}
	zsu(buf[0], 0, n*8, u(dv))
	return buf[0][:n]
}

// n bit int in uint to int;
func udn(v, n uint64) int64 {
	if v&(1<<(n-1)) != 0 {
		return -d((v << (64 - n + 1)) >> (64 - n + 1))
	} else {
		return d((v << (64 - n)) >> (64 - n))
	}
}

// n bit int in uint to uint;
func dun(v d, n uint64) uint64 {
	if v < 0 {
		return u((v<<(64-n+1))>>(64-n+1)) | 1<<(n-1)
	} else {
		return u((v << (64 - n + 1)) >> (64 - n + 1))
	}
}

// any to float64;
func a2f(a any) (v float64) {
	var s string
	switch a.(type) {
	case []byte:
		s = string(a.([]byte))
	case string:
		s = string(a.(string))
	default:
		E("type error")
	}
	i := 0
	if s[i] == '-' || s[i] == '+' {
		i += 1
		if i < len(s) && !(s[i+1] >= '0' && s[i+1] <= '9') {
			return 0
		}
	}
	for ; i < len(s); i++ {
		if !(s[i] >= '0' && s[i] <= '9') {
			if s[i] == '.' {
				i += 1
				if i < len(s) && s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
					}
				} else {
					i -= 1
				}
			}
			if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
				i += 1
				if s[i] == '-' || s[i] == '+' {
					i += 1
				}
				if s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
					}
				} else {
					i -= 1
					if s[i] == '-' || s[i] == '+' {
						i -= 1
					}
				}
			}
			break
		}
	}
	P(s[:i])
	f64, f64e := strconv.ParseFloat(s[:i], 64)
	if f64e == nil {
		return f64
	}
	return 0
}

func f2a(v float64) string {
	return strconv.FormatFloat(v, 'g', 15, 64)
}

func abs[T Signed](a T) T {
	if a < 0 {
		return -a
	}
	return a
}

func zgn[A Number](b []byte, start, end A) (val A) {
	return A(zgu(b, u(start), u(end)))
}

// bytes get uint64; 0 from b left to right;if b length 0 return 0;
func zgu(b []byte, start, end uint64) (val uint64) {
	if len(b) == 0 {
		return 0
	}
	n := start / 8
	if start%8 == 0 {
		n2 := (end - start) / 8
		for i := uint64(0); i < n2; i += 1 {
			val = val<<8 | uint64(b[n+i])
		}
		if end%8 != 0 {
			val = val<<((end-start)%8) | uint64(b[n+n2]>>(int(end-start)%8))
		}
		return val
	} else {
		lsiz := 8 - start%8
		if end-start < lsiz {
			lsiz = end - start
			return u(b[n]<<start%8) >> (8 - (start%8 + lsiz))
		} else {
			val = uint64((b[n] << (8 - lsiz)) >> lsiz)
		}
		n2 := ((end - start) - lsiz) / 8
		for i := uint64(0); i < n2; i += 1 {
			val = val<<8 | uint64(b[n+i+1])
		}
		if end%8 != 0 {
			if ((end-start)-lsiz)%8 >= 0 {
				val = val<<(((end-start)-lsiz)%8) | uint64(b[n+n2+1]>>(int((end-start)-lsiz)%8))
			}
		}
		return val
	}
}

// bytes set uint64;
func zsn[A Number](b []byte, start, end, val A) error {
	return zsu(b, u(start), u(end), u(val))
}
func zsu(b []byte, start, end, val uint64) error {
	n := start / 8
	if start%8 != 0 {
		scnt := 8 - start%8
		if end-start < scnt {
			scnt = end - start
		}
		if end-start <= 8 && end < start+(8-start%8) {
			b[n] = bms(b[n], int(start%8), int(end%8-start%8), byte(val))
			return nil
		}
		b[n] = brs(b[n], int(scnt), byte(val>>(end-start-scnt)))
		n2 := (end - start - (8 - start%8)) / 8
		for i := u0; i < n2; i += 1 {
			b[n+i+1] = byte(val >> ((end - start) - (scnt + i*8) - 8))
		}
		if (end-start-scnt)%8 != 0 {
			m := n + n2 + 1
			if ((end-start)-(8-start%8))%8 >= 0 {
				b[m] = bls(b[m], int(end-start-scnt)%8, byte(val))
			}
		}
		return nil
	} else {
		n2 := (end - start) / 8
		for i := u0; i < n2; i += 1 {
			b[n+i] = byte(val >> ((end - start) - i*8 - 8))
		}
		if end%8 != 0 {
			m := n + n2
			mv := 8 - start%8
			if mv == 8 {
				mv = 0
			}
			b[m] = bls(b[m], int((end-start)-mv)%8, byte(val))
		}
		return nil
	}
}

// byte ledt set value;
func bls(ob byte, vbn int, lb byte) byte {
	return ob&((1<<(8-vbn))-1) | lb<<(8-vbn)
}

// byte ledt get value;
func blg(ob byte, vbn int) byte {
	return ob >> (8 - vbn)
}

// byte right set value;
func brs(ob byte, vbn int, v byte) byte {
	return ob&(((1<<(8-vbn))-1)<<vbn) | v
}

// byte right get value;
func brg(ob byte, vbn int) byte {
	return ob << (8 - vbn) >> (8 - vbn)
}

// byte middle set value;
func bms(ob byte, st, vbn int, v byte) byte {
	return ob&^(((1<<vbn)-1)<<(8-st-vbn)) | v<<(8-st-vbn)
}

// byte middle get value;
func bmg(ob byte, st, vbn int) byte {
	return ob & (((1 << vbn) - 1) << (8 - st - vbn))
}

// uint64 lefdt set value;
func uls(ob uint64, vbn int, lb u) uint64 {
	return ob&((1<<(64-vbn))-1) | lb<<(64-vbn)
}

// uint64 left get value;
func ulg(ob uint64, vbn int) uint64 {
	return ob >> (64 - vbn)
}

// uint64 get bits by bit pisitions
func ugv(ob uint64, pos ...int) (ret uint64) {
	n := len(pos)
	for _, p := range pos {
		ret |= 1 & (ob >> (64 - p)) << (n - 1)
		n -= 1
	}
	return ret
}

// uint64 right set value;
func urs(ob uint64, vbn int, v u) u {
	return ob&(((1<<(64-vbn))-1)<<vbn) | v
}

// uint64 right get value;
func urg(ob uint64, vbn int) u {
	return ob << (64 - vbn) >> (64 - vbn)
}

// uint64 middle set value;
func ums(ob u, st, vbn int, v u) u {
	return ob&^(((1<<vbn)-1)<<(64-st-vbn)) | v<<(64-st-vbn)
}

// uint64 middle get value;
func umg(ob u, st, vbn int) u {
	return ob & (((1 << vbn) - 1) << (64 - st - vbn))
}

// any integer middle get;
func itg[T Integer](ob T, st, vbn int) T {
	return ob & (((1 << vbn) - 1) << (64 - st - vbn))
}

type FileLineIter struct {
	f  *os.File
	bl *bufio.Reader
}

// file open with create append;
func flio(path string) (fli *FileLineIter) {
	dir := padi(paa(path))
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	of, ofe := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if ofe != nil {
		P(ofe)
	}
	bl := bufio.NewReader(of)
	return &FileLineIter{f: of, bl: bl}
}

func (fli *FileLineIter) Next() (z, error) {
	li, er := fli.bl.ReadBytes('\n')
	return li, er
}

func (fli *FileLineIter) Close() error {
	return fli.f.Close()
}

// path funcs

// path modify time
func pamtm(pa string) (m time.Time) {
	st, ste := os.Stat(pa)
	if ste == nil {
		return st.ModTime()
	} else {
		return now()
	}
}

// path env find name
func paefn(name string) (fullpath s) {
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]")
		for _, pa := range pals {
			if pae(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	diall(dicur(), func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if shs(pa, "/"+name) {
			fullpath = pa
			return 1
		}
		return 0
	})
	return fullpath
}

// dir parent dirs
func dips(dipath string) (pds []s) {
	es := []string{}
	ss := srs(dipath, "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	return es
}

// dir parent dirs find file;
func dipff(dipath, name string) (fullpath s) {
	es := []string{}
	ss := srs(dipath, "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]]")
		for _, pa := range pals {
			if fie(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	diall(dicur(), func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if bdir == false {
			if shs(pa, "/"+name) {
				fullpath = pa
				return 1
			}
		}
		return 0
	})
	return fullpath
}

// dir parent dirs find dir;
func dipfd(dirpath, name string) (fullpath s) {
	es := []string{}
	ss := srs(dirpath, "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]]")
		for _, pa := range pals {
			if die(pa + "/" + name) {
				return distd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	diall(dicur(), func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if bdir == true {
			if shs(pa, "/"+name) {
				fullpath = pa
				return 1
			}
		}
		return 0
	})
	return fullpath
}

// path find file;
func envff(name string) (fullpath s) {
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]]")
		for _, pa := range pals {
			if fie(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	diall(dicur(), func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if bdir == false {
			if shs(pa, "/"+name) {
				fullpath = pa
				return 1
			}
		}
		return 0
	})
	return fullpath
}

// path find dir;
func envfd(name string) (fullpath s) {
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]]")
		for _, pa := range pals {
			if die(pa + "/" + name) {
				return distd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	diall(dicur(), func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if bdir == true {
			if shs(pa, "/"+name) {
				fullpath = pa
				return 1
			}
		}
		return 0
	})
	return fullpath
}

// path evn regex find
func paerf(namerx string) (fullpath s) {
	namere, er := regexp.Compile(namerx)
	if er != nil {
		return ""
	}
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]]")
		for _, pa := range pals {
			fis := disbf(pa)
			for _, fp := range fis {
				if namere.MatchString(fp) {
					return fp
				}
			}
		}
	}
	es = es[:0]
	diall(dicur(), func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if bdir == false {
			if namere.MatchString(pa) {
				fullpath = pa
				return 1
			}
		}
		return 0
	})
	return fullpath
}

func past(path string) fs.FileInfo {
	st, ste := os.Stat(path)
	if ste == nil {
		return st
	}
	return nil
}

func pastd(path string) string {
	return regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, "/")
}

// path dir
func padi(pa s) s {
	pa = paa(pa)
	pa = strr(pa, "/\\")
	pi := sla(pa, "/\\")
	if pi == -1 {
		return ""
	}
	return pa[:pi+1]
}

// path last name
func paln(pa s) s {
	pa = trr(pa, "/\\")
	if len(pa) > 0 {
		if strings.HasSuffix(pa, "/") || strings.HasSuffix(pa, "\\") {
			pa = pa[:len(pa)-1]
			pos := strings.LastIndexAny(pa, "/\\")
			if pos != -1 {
				return pa[pos+1:]
			} else {
				return pa
			}
		} else {
			filepa2 := pa
			if strings.HasSuffix(filepa2, "/") {
				pa = pa[:len(pa)-1]
				pos := strings.LastIndexAny(pa, "/\\")
				if pos != -1 {
					return pa[pos+1:]
				} else {
					return pa
				}
			} else {
				pos1 := strings.LastIndexAny(pa, "/\\")
				if pos1 == -1 {
					return ""
				}
				pa = pa[:pos1]
				pos2 := strings.LastIndexAny(pa, "/\\")
				if pos2 != -1 {
					return pa[pos2+1:]
				} else {
					return pa
				}
			}
		}
	}
	return ""
}

// path sile
func pasi(pa s) int64 {
	st, ste := os.Stat(pa)
	if ste == nil {
		if st.IsDir() {
			totalsize := d0
			dorl := 0
			diall(distd(pa), func(pa string, isdir, islink bool, di fs.DirEntry) int {
				im, ime := di.Info()
				if ime == nil {
					totalsize += im.Size()
				}
				return dorl
			})
			return totalsize
		} else {
			return st.Size()
		}
	}
	return 0
}

// path to absolute full path;
func paa(path string) string {
	if path == "" {
		return ""
	}
	var bprefixslash bool
	if path[0] == '/' || path[0] == '\\' {
		bprefixslash = true
	}
	var bsepend bool
	if path[len(path)-1] == '/' || path[len(path)-1] == '\\' {
		bsepend = true
	}
	path = regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, "/")
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	cdir := ""
	if runtime.GOOS == "windows" {
		if path[1] != ':' {
			cdir = dicur()
		}
	} else if path[0] != '/' {
		cdir = dicur()
	}
	cdirls := strings.Split(cdir, "/")
	if len(cdirls) > 0 {
		cdirls = cdirls[:len(cdirls)-1]
	}
	if path[0] == '/' || path[1] == ':' {
		if len(cdirls) > 0 {
			cdirls = cdirls[:1]
		}
	}
	pathls := strings.Split(path, "/")
	for i := 0; i < len(pathls); i++ {
		if pathls[i] == "." || pathls[i] == "" {
			if bprefixslash && len(cdirls) == 0 {
				cdirls = append(cdirls, "")
			}
		} else if pathls[i] == ".." {
			if len(pathls)-1 >= 0 {
				cdirls = cdirls[:len(cdirls)-1]
			}
		} else {
			cdirls = append(cdirls, pathls[i])
		}
	}
	okpath := strings.Join(cdirls, "/")
	if bsepend {
		okpath += "/"
	}
	if die(okpath) {
		if !strings.HasSuffix(okpath, "/") {
			okpath += "/"
		}
	}
	return okpath
}

// path to absolute path;path can be url;referpath 如是目录必须"/"结尾;"
func paar(path, referpath string) string {
	if path == "" {
		return ""
	}
	if si(path, "://") != -1 {
		nsi := si(path, "#")
		if nsi != -1 {
			path = path[:nsi]
		}
		return path
	}
	if path[0] == '/' || path[1] == ':' {
		return path
	}
	var bprefixslash bool
	if path[0] == '/' || path[0] == '\\' {
		bprefixslash = true
	}
	var bsepend bool
	if path[len(path)-1] == '/' || path[len(path)-1] == '\\' {
		bsepend = true
	}
	path = regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, "/")
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	cdir := referpath
	cdirls := strings.Split(cdir, "/")
	if len(cdirls) > 0 {
		cdirls = cdirls[:len(cdirls)-1]
	}
	if path[0] == '/' || path[1] == ':' {
		if len(cdirls) > 0 {
			cdirls = cdirls[:1]
		}
	}
	pathls := strings.Split(path, "/")
	for i := 0; i < len(pathls); i++ {
		if pathls[i] == "." || pathls[i] == "" {
			if bprefixslash && len(cdirls) == 0 {
				cdirls = append(cdirls, "")
			}
		} else if pathls[i] == ".." {
			if len(pathls)-1 >= 0 {
				cdirls = cdirls[:len(cdirls)-1]
			}
		} else {
			cdirls = append(cdirls, pathls[i])
		}
	}
	if len(cdirls) >= 3 && len(cdirls[0]) > 0 && cdirls[0][len(cdirls[0])-1] == ':' && cdirls[1] == "" && cdirls[2] == "" {
		for i := 0; i < len(cdirls); i += 1 {
			cdirls[i] = slo(cdirls[i])
			if i == 0 {
				break
			}
		}
	}
	okpath := strings.Join(cdirls, "/")
	if bsepend {
		okpath += "/"
	}
	return okpath
}

// path to relative;
func parel(pa string) string {
	pa = pastd(pa)
	cdir := dicur()
	p1s := regexp.MustCompile("[/\\\\]").Split(pa, -1)
	p2s := regexp.MustCompile("[/\\\\]").Split(cdir, -1)
	i := 0
	for i = 0; i < len(p1s); i++ {
		if i < len(p2s) && p1s[i] == p2s[i] {
			continue
		} else {
			break
		}
	}
	pathnew := ""
	for j := 0; j < len(p1s)-(i+1); j++ {
		pathnew += ".." + "/"
	}
	pathnew += strings.Join(p2s[i:], "/")
	return pathnew
}

// path to relative refer;
func parelr(pa, refpath string) string {
	pa = pastd(pa)
	cdir := refpath
	p1s := strings.Split(pa, "/")
	p2s := strings.Split(cdir, "/")
	i := 0
	for i = 0; i < len(p1s); i++ {
		if i < len(p2s) && p1s[i] == p2s[i] {
			continue
		} else {
			break
		}
	}
	pathnew := ""
	for j := 0; j < len(p1s)-(i+1); j++ {
		pathnew += "../"
	}
	pathnew += strings.Join(p2s[i:], "/")
	return pathnew
}

// path exist;
func pae(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		return true
	} else {
		return false
	}
}

// strings funcs
// strings compare
func sscmp(s1, s2 []s) int {
	mi := min(len(s1), len(s2))
	for i := 0; i < mi; i += 1 {
		if cv := scmp(s1[i], s2[i]); cv != 0 {
			return cv
		}
	}
	if len(s1) > len(s2) {
		return 1
	} else if len(s1) < len(s2) {
		return -1
	} else {
		return 0
	}
}

// strings remove empty
func srms(ss []s) (so []s) {
	for i := len(ss) - 1; i >= 0; i -= 1 {
		if ss[i] == "" {
			ss = append(ss[:i], ss[i+1:]...)
		}
	}
	return ss
}

// strings remove value
func srmv(ss []s, val s) (so []s) {
	for i := len(ss) - 1; i >= 0; i -= 1 {
		if ss[i] == val {
			ss = append(ss[:i], ss[i+1:]...)
		}
	}
	return ss
}

// strings remove by regex
func srmre(ss []s, re *regexp.Regexp) (so []s) {
	for i := len(ss) - 1; i >= 0; i -= 1 {
		if re.MatchString(ss[i]) {
			ss = append(ss[:i], ss[i+1:]...)
		}
	}
	return ss
}

// string funcs
// string is integer
func siI(v s) (b bool) {
	return numre.MatchString(v)
}

// string is float
func sif(v s) (b bool) {
	hn := false
	for i := 0; i < len(v); i += 1 {
		if cid(rune(v[i])) {
			hn = true
		} else if i+1 < len(v) && v[i] == '.' && cid(rune(v[i+1])) {
			return true
		} else if i+1 < len(v) && clw(rune(v[i])) == 'e' && cid(rune(v[i+1])) {
			return true
		} else {
			return hn
		}
	}
	return hn
}

func sitm(v s) (b bool) {
	if tmre.MatchString(v) {
		return true
	}
	return b
}

// string split by seporater;
func ssp(s0 any, sep s) []s {
	switch s0.(type) {
	case z:
		return strings.Split(s(s0.(z)), s(sep))
	case s:
		return strings.Split(s(s0.(s)), s(sep))
	default:
		E("type errror", ts(s0))
	}
	return nil
}

// string split by seporater n;
func sspn(s0 s, sep s, n int) []s {
	return strings.SplitN(s0, s(sep), n)
}

// bytes split by seporater;
func zsp(s0 z, sep any) []z {
	switch sep.(type) {
	case s:
		return bytes.Split(s0, z(sep.(s)))
	case z:
		return bytes.Split(s0, z(sep.(z)))
	default:
		return bytes.Split(s0, az(sep))
	}
}

// string first split string;
func sfs(s0, sep s) s {
	i := si(s0, sep)
	if i == -1 {
		i = len(s0)
	}
	return s0[:i]
}

// string split string 0;
func ss0(s0, sep s) s {
	i := si(s0, sep)
	if i == -1 {
		i = len(s0)
	}
	return s0[:i]
}

// bytes first split bytes;
func zfs(s0, sep z) z {
	i := zi(s0, sep)
	return s0[:i]
}

// bytes first time;
func zft(s0 z) time.Time {
	s1 := tmre.Find(s0)
	return stm(s(s1))
}

func ddz(v dd) z {
	return []byte{byte(v)}
}

func uuz(v uu) z {
	return []byte{byte(v)}
}

// string concate bytes;
func sco(as ...any) (o s) {
	return scos("", as...)
}

func scos(sep s, as ...any) (o s) {
	ob := []byte{}
	for ai, a := range as {
		switch a.(type) {
		case s:
			ob = append(ob, z(a.(s))...)
		case []byte:
			ob = append(ob, z(a.(z))...)
		case I:
			ob = append(ob, z(Iz(a.(I)))...)
		case U:
			ob = append(ob, z(Uz(a.(U)))...)
		case d:
			ob = append(ob, z(dz(a.(d)))...)
		case u:
			ob = append(ob, z(uz(a.(u)))...)
		case d4:
			ob = append(ob, z(d4z(a.(d4)))...)
		case u4:
			ob = append(ob, z(u4z(a.(u4)))...)
		case d2:
			ob = append(ob, z(d2z(a.(d2)))...)
		case u2:
			ob = append(ob, z(u2z(a.(u2)))...)
		case dd:
			ob = append(ob, z(ddz(a.(dd)))...)
		case uu:
			ob = append(ob, z(uuz(a.(uu)))...)
		case f:
			ob = append(ob, z(fz(a.(f)))...)
		case f4:
			ob = append(ob, z(f4z(a.(f4)))...)
		case []s:
			for _, v := range a.([]s) {
				ob = append(ob, z(v)...)
			}
		case [][]byte:
			for _, v := range a.([]z) {
				ob = append(ob, z(v)...)
			}
		case []I:
			for _, v := range a.([]I) {
				ob = append(ob, z(Iz(v))...)
			}
		case []U:
			for _, v := range a.([]U) {
				ob = append(ob, z(Uz(v))...)
			}
		case []d:
			for _, v := range a.([]d) {
				ob = append(ob, z(dz(v))...)
			}
		case []u:
			for _, v := range a.([]u) {
				ob = append(ob, z(uz(v))...)
			}
		case []d4:
			for _, v := range a.([]d4) {
				ob = append(ob, z(d4z(v))...)
			}
		case []u4:
			for _, v := range a.([]u4) {
				ob = append(ob, z(u4z(v))...)
			}
		case []d2:
			for _, v := range a.([]d2) {
				ob = append(ob, z(d2z(v))...)
			}
		case []u2:
			for _, v := range a.([]u2) {
				ob = append(ob, z(u2z(v))...)
			}
		case []dd:
			for _, v := range a.([]dd) {
				ob = append(ob, z(ddz(v))...)
			}
		// case []uu:
		// 	ob = append(ob, z(uuz(a.(uu)))...)
		case []f:
			for _, v := range a.([]f) {
				ob = append(ob, z(fz(v))...)
			}
		case []f4:
			for _, v := range a.([]f4) {
				ob = append(ob, z(f4z(v))...)
			}
		default:
			E("type error", ts(a))
		}
		if ai != len(as)-1 {
			ob = append(ob, z(sep)...)
		}
	}
	return s(ob)
}

// string replace all string;
func sr(s0, sf, sr s) s {
	return strings.Replace(s0, sf, sr, -1)
}

// // string regex replace all match string;
// func srs(s0, frx, sr s) s {
// 	return regexp.MustCompile(frx).ReplaceAllString(s0, sr)
// }

// string regex find a string;
func srg(s0, frx s) s {
	return regexp.MustCompile(frx).FindString(s0)
}

// string regex find all strings;
func srfa(s0, frx s) []s {
	return regexp.MustCompile(frx).FindAllString(s0, -1)
}

// string replace by express #1 #2...;
func sre(source, find, repw string) s {
	return s(zrre(z(source), find, repw))
}

// trim
func tri(s0, v s) s {
	return strings.Trim(s0, v)
}

// trim right
func trr(s0, v s) s {
	return strings.TrimRight(s0, v)
}

// trim left;
func trl(s0, v s) s {
	return strings.TrimLeft(s0, v)
}

// trim space;
func trs(s0 s) s {
	return strings.Trim(s0, " \r\n\t")
}

// string index -1 return 0;
func si0(s0, sf s) I {
	pos := strings.Index(s0, sf)
	if pos == -1 {
		return 0
	}
	return pos
}

// string index -1 return max;
func sim(s0, sf s) I {
	pos := strings.Index(s0, sf)
	if pos == -1 {
		return len(s0)
	}
	return pos
}

// string last index any;
func sla(s0, sf s) I {
	return strings.LastIndexAny(s0, sf)
}

// is string prefix with;
func isp(s0, sf s) bool {
	return strings.HasPrefix(s0, sf)
}

// is string suffix with;
func iss(s0, sf s) bool {
	return strings.HasSuffix(s0, sf)
}

// string prefix with;
func spre(s0, sf s) bool {
	return strings.HasPrefix(s0, sf)
}

// string suffix with;
func ssuf(s0, sf s) bool {
	return strings.HasSuffix(s0, sf)
}

// string to low;
func slo(s0 s) s {
	return strings.ToLower(s0)
}

// string to upper;
func sup(s0 s) s {
	return strings.ToUpper(s0)
}

// bytes find replace;
func zr(s0, sf, sr z) z {
	return bytes.Replace(s0, sf, sr, -1)
}

// bytes regex find replace bytes;
func zrz(s0 z, frx s, sr z) z {
	return regexp.MustCompile(string(frx)).ReplaceAll(s0, sr)
}

// file append data;
func fa(filepath string, data []byte) error {
	dir := padi(paa(filepath))
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}

	ff, ffe := os.OpenFile(filepath, os.O_CREATE|os.O_WRONLY, 0666)
	if ffe != nil {
		return ffe
	}
	defer ff.Close()
	_, e2 := ff.Seek(0, os.SEEK_END)
	if e2 != nil {
		return e2
	}
	_, e := ff.Write(data)
	if e != nil {
		return e
	}
	return nil
}

func bnI(b bool) int {
	if b {
		return 1
	}
	return 0
}

func Ibn(i int) (b bool) {
	if i == 0 {
		return false
	}
	return true
}

// bytes is all zero
func ziz(v z) bool {
	for _, a := range v {
		if a != 0 {
			return false
		}
	}
	return true
}

func zb(v z) bool {
	if ziz(v) {
		return false
	}
	if bytes.Compare(v, z("true")) == 0 {
		return true
	} else {
		return false
	}
}

// bool funcs
// boolean any to string;
func Bas(b any) string {
	switch b.(type) {
	case bool:
		if b.(bool) {
			return "true"
		} else {
			return "false"
		}
	case int:
		if b.(int) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int8:
		if b.(int8) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int16:
		if b.(int16) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int32:
		if b.(int32) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int64:
		if b.(int64) != 0 {
			return "true"
		} else {
			return "false"
		}

	case uint:
		if b.(uint) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint8:
		if b.(uint8) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint16:
		if b.(uint16) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint32:
		if b.(uint32) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint64:
		if b.(uint64) != 0 {
			return "true"
		} else {
			return "false"
		}
	case string:
		if b.(string) == "false" || b.(string) == "0" || b.(string) == "" {
			return "false"
		} else {
			return "true"
		}
	case []byte:
		if s(b.(z)) == "false" || s(b.(z)) == "0" || s(b.(z)) == "" {
			return "false"
		} else {
			return "true"
		}
	default:
		E("type error")
	}
	return "false"
}

// string to bool;
func sB(s0 s) bool {
	if s0 == "false" || s0 == "0" || s0 == "" {
		return false
	} else {
		return true
	}
}

// encode flate compress;level [-2, 9];
func enflate(src []byte, level int, outbuf []byte) []byte {
	b := bytes.NewBuffer(outbuf)
	b.Reset()
	zw, err := flate.NewWriter(b, level)
	if err != nil {
		E("enflate error", err)
	}
	zw.Write(src)
	zw.Close()
	return b.Bytes()
}

// decode flate compress;
func deflate(src, outbuf []byte) []byte {
	if len(src) == 0 {
		return []byte{}
	}
	b := bytes.NewBuffer(src)
	zr := flate.NewReader(nil)
	if err := zr.(flate.Resetter).Reset(b, nil); err != nil {
		E("deflate error", err)
	}
	b2 := bytes.NewBuffer(outbuf)
	b2.Reset()
	outw := bufio.NewWriter(b2)
	if _, err := io.Copy(outw, zr); err != nil {
		E("deflate rror", err)
	}
	if err := zr.Close(); err != nil {
		E("deflate error", err)
	}
	return b2.Bytes()
}

// gzip compress;
func engz(data []byte, outbuf []byte) []byte {
	b := bytes.NewBuffer(outbuf)
	b.Reset() //初始化后应该reset
	gzw := gzip.NewWriter(nil)
	defer gzw.Close()
	gzw.Write(data)
	gzw.Flush()
	return b.Bytes()
}

// gzip uncompress
func degz(data []byte, outbuf []byte) []byte {
	b := bytes.NewBuffer(nil)
	binary.Write(b, binary.LittleEndian, data)
	r, err := gzip.NewReader(b)
	if err != nil {
		return nil
	} else {
		//no size no use outbuf;
		defer r.Close()
		undatas, err := ioutil.ReadAll(r)
		if err != nil {
			return nil
		}
		return undatas
	}
}

func ensnappy(data, outbuf []byte) []byte {
	return snappy.Encode(outbuf, data)
}

// 解压byte
func desnappy(data, outbuf []byte) []byte {
	un, _ := snappy.Decode(outbuf, data)
	return un
}

func enlz4(src, outbuf []byte) []byte {
	b := bytes.NewBuffer(outbuf)
	b.Reset()
	zw := lz4.NewWriter(b)
	zw.Write(src)
	zw.Close()
	return b.Bytes()
}

func delz4(src, outbuf []byte) []byte {
	wr := bytes.NewBuffer(outbuf)
	wr.Reset()
	var b *bytes.Reader
	b = bytes.NewReader(src)
	zr := lz4.NewReader(b)
	uncompressedSize, err := io.Copy(wr, zr)
	if err != nil {
		fmt.Println("Lz4Decode src", src)
		E(":Lz4Lz4Decode error")
	}
	unbs := wr.Bytes()
	if len(unbs) != int(uncompressedSize) {
		E(":error")
	}
	return unbs
}

func enxz(src, outbuf []byte) []byte {
	b := bytes.NewBuffer(outbuf)
	b.Reset()
	w, err := xz.NewWriter(b)
	if err != nil {
		log.Fatalf("xz.NewWriter error %s", err)
	}
	if _, err := io.WriteString(w, string(src)); err != nil {
		log.Fatalf("WriteString error %s", err)
	}
	if err := w.Close(); err != nil {
		log.Fatalf("w.Close error %s", err)
	}
	return b.Bytes()
}

func dexz(src, outbuf []byte) []byte {
	if len(src) == 0 {
		return []byte{}
	}
	wr := bytes.NewBuffer(outbuf)
	wr.Reset()
	b := bytes.NewBuffer(src)
	xzr, xzre := xz.NewReader(b)
	if xzre != nil {
		log.Fatalf("NewReader error %s", xzre)
	}
	uncompressedSize, err := io.Copy(wr, xzr)
	if err != nil {
		log.Fatalf("io.Copy error %s", err)
	}
	unbs := wr.Bytes()
	if len(unbs) != int(uncompressedSize) {
		E(":error")
	}
	return unbs
}

func srnd(min, max int) (outs string) {
	sublen := min + rand.Intn(max-min+1)
	outbs := make([]byte, 0, sublen)
	for i := 0; i < sublen; i++ {
		outbs = append(outbs, byte(32+rand.Intn(127-32)))
	}
	return string(outbs)
}

func zrnd(min, max int, buf []byte) (outbt []byte) {
	zb := bytes.NewBuffer(buf)
	zb.Reset()
	size := min + rand.Intn(max-min)
	for i := min; i < size; i++ {
		zb.WriteByte(byte(rand.Intn(256)))
	}
	return zb.Bytes()
}

// [0,1)
func frnd() f {
	return rand.Float64()
}

// [0,1)
func f4rnd() f4 {
	return rand.Float32()
}

// full int rand;
func Irnd() I {
	return rand.Intn(2)<<31 | rand.Int()
}

// full int64 rand;
func drnd() (out d) {
	return rand.Int63n(2)<<63 | rand.Int63()
}

// full int rand;
func Irndn(n I) I {
	return rand.Intn(n)
}

// full int64 rand;
func drndn(n int64) (out d) {
	return rand.Int63n(n)
}

// int  rand by range;
func Irndr(min, max int) (out I) {
	return min + rand.Intn(max-min)
}

// int64 rand by range;
func drndr(min, max int64) (out d) {
	return min + rand.Int63n(max-min)
}

func urnd() (out u) {
	return rand.Uint64()
}

func u4rnd() (out u4) {
	return rand.Uint32()
}

func Imax(vs ...I) I {
	ma := math.MinInt
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func Umax(vs ...U) U {
	ma := U0
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func dmax(vs ...d) d {
	ma := dma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func umax(vs ...u) u {
	ma := uma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func d4max(vs ...d4) d4 {
	ma := d4ma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func u4max(vs ...u4) u4 {
	ma := u4ma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func d2max(vs ...d2) d2 {
	ma := d2ma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func u2max(vs ...u2) u2 {
	ma := u2ma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func ddmax(vs ...dd) dd {
	ma := ddma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func uumax(vs ...uu) uu {
	ma := uuma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

// bytes to hex;
func zh(bs []byte) string {
	return hex.EncodeToString(bs)
}

func tcmp[A Sortable](a, b A) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}

func Icmp(a, b int) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}

func ddcmp(a, b int8) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func d2cmp(a, b int16) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func d4cmp(a, b int32) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func dcmp(a, b int64) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func Ucmp(a, b uint) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func uucmp(a, b uint8) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func u2cmp(a, b uint16) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func u4cmp(a, b uint32) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func ucmp(a, b uint64) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}

// any number to float64 bytes
func anfz(v any, buf ...z) (fz []byte) {
	if len(buf) > 0 {
		fz = buf[0]
	} else {
		fz = make([]byte, 8)
	}
	switch v.(type) {
	case uint8:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint8))))
	case uint16:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint16))))
	case uint32:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint32))))
	case uint64:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint64))))
	case int8:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int8))))
	case int16:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int16))))
	case int32:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int32))))
	case int64:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int64))))
	case int:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int))))
	case uint:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint))))
	case float32:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(float32))))
	case float64:
		binary.BigEndian.PutUint64(fz, math.Float64bits(v.(float64)))
	case []byte:
		ff := sf(string(v.([]byte)))
		binary.BigEndian.PutUint64(fz, math.Float64bits(ff))
	case string:
		ff := sf(v.(string))
		binary.BigEndian.PutUint64(fz, math.Float64bits(ff))
	default:
		E("type error", reflect.TypeOf(v).String())
	}
	return fz
}

// string float to float64 bytes
func sfz(s0 s, buf ...z) (z0 z) {
	if len(buf) == 0 {
		buf = append(buf, make(z, 8))
	}
	ff := sf(s0)
	binary.BigEndian.PutUint64(buf[0], math.Float64bits(ff))
	return buf[0]
}

// any number to float64 string
func anfs(v any) (fs s) {
	switch v.(type) {
	case uint8:
		return fmt.Sprintf("%d", v.(uint8))
	case uint16:
		return fmt.Sprintf("%d", v.(uint16))
	case uint32:
		return fmt.Sprintf("%d", v.(uint32))
	case uint64:
		return fmt.Sprintf("%d", v.(uint64))
	case int8:
		return fmt.Sprintf("%d", v.(int8))
	case int16:
		return fmt.Sprintf("%d", v.(int16))
	case int32:
		return fmt.Sprintf("%d", v.(int8))
	case int64:
		return fmt.Sprintf("%d", v.(int64))
	case int:
		return fmt.Sprintf("%d", v.(int))
	case uint:
		return fmt.Sprintf("%d", v.(uint))
	case float32:
		return fmt.Sprintf("%g", v.(float32))
	case float64:
		return fmt.Sprintf("%g", v.(float64))
	case []byte:
		return string(v.([]byte))
	case string:
		return v.(string)
	default:
		E("type error", reflect.TypeOf(v).String())
	}
	return "0"
}

// sort many slice;must have left right;
func sorm[T Sortable](cmpf func(T, T) int, pgetf func(p int), setpif func(lp, ri int), psetf func(p int), key []T, left, right int) {
	if right-left <= 1 {
		return
	}
	p := (left + right) / 2
	temp := key[p]
	pgetf(p)
	i, j := left, right
	for i <= j {
		for j >= p && key[j] >= temp {
			j--
		}
		if j > p {
			key[p] = key[j]
			setpif(p, j)
			p = j
		}
		for i <= p && key[i] <= temp {
			i++
		}
		if i < p {
			key[p] = key[i]
			setpif(p, i)
			p = i
		}
	}
	key[p] = temp
	psetf(p)
	if p-left > 1 {
		sorm[T](cmpf, pgetf, setpif, psetf, key, left, p-1)
	}
	if right-p > 1 {
		sorm[T](cmpf, pgetf, setpif, psetf, key, p+1, right)
	}
}

// sort any slice;变为非递归应该更快
func sor[T any](cmpf func(a, b T) int, v []T) (o []T) {
	if len(v) <= 1 {
		return o
	}
	left := 0
	right := len(v) - 1
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && cmpf(v[j], temp) >= 0 {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && cmpf(v[i], temp) <= 0 {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		sor[T](cmpf, v[left:p])
	}
	if right-p > 1 {
		sor[T](cmpf, v[p+1:right+1])
	}
	return v
}

// sort plain without recursion;
func sorp[T any](cmpf func(a, b T) int, v0 []T) (o []T) {
	var vv [][]T
	vv = append(vv, v0)
	vvi := 0
	for vvi < len(vv) {
		v := vv[vvi]
		left := 0
		right := len(v) - 1
		if right <= left {
			vvi += 1
			continue
		}
		p := (left + right) / 2
		temp := v[p]
		i, j := left, right
		for i < j {
			for j > p && cmpf(v[j], temp) >= 0 {
				j--
			}
			if j > p {
				v[p] = v[j]
				p = j
			}
			for i < p && cmpf(v[i], temp) <= 0 {
				i++
			}
			if i < p {
				v[p] = v[i]
				p = i
			}
		}
		v[p] = temp
		vvi += 1
		if p-left > 1 {
			vv = append(vv, v[left:p])
		}
		if right-p > 1 {
			vv = append(vv, v[p+1:right+1])
		}
	}
	return v0
}

// string or bytes md5 string
func m5s(v any) (hs s) {
	m5 := md5.New()
	switch a := v.(type) {
	case string:
		m5.Write(z(a))
	case []byte:
		m5.Write(a)
		return ""
	}
	return zh(m5.Sum(nil))
}

// string or bytes sha1 string
func h1s(v any) (hs s) {
	ha := sha1.New()
	switch a := v.(type) {
	case string:
		ha.Write(z(a))
	case []byte:
		ha.Write(a)
		return ""
	}
	return zh(ha.Sum(nil))
}

// string or bytes sha256 string
func h256s(v any) (hs s) {
	ha := sha256.New()
	switch a := v.(type) {
	case string:
		ha.Write(z(a))
	case []byte:
		ha.Write(a)
		return ""
	}
	return zh(ha.Sum(nil))
}

// string or bytes sha512 string
func h512s(v any) (hs s) {
	ha := sha512.New()
	switch a := v.(type) {
	case string:
		ha.Write(z(a))
	case []byte:
		ha.Write(a)
		return ""
	}
	return zh(ha.Sum(nil))
}

func ha64(v []byte) (ha u) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return hash
}

func ha56(v []byte) (ha u) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return (hash << 8) >> 8
}

func ha48(v []byte) (ha u) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return (hash << 16) >> 16
}

func ha40(v []byte) (ha u) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return (hash << 24) >> 24
}

func ha32(v []byte) (ha u4) {
	var hash, seed uint32 = lu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return hash
}

func ha24(v []byte) (ha u4) {
	var hash, seed uint32 = lu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return (hash << 8) >> 8
}

func ha64z(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 48), byte(hash >> 40), byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func ha56z(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 48), byte(hash >> 40), byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func ha48z(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 40), byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func ha40z(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func ha32z(v []byte) (ha []byte) {
	var hash, seed uint32 = lu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return []byte{byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func ha24z(v []byte) (ha []byte) {
	var hash, seed uint32 = lu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return []byte{byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

// calc bkdr hash uint64;
func bku(key any) (hash uint64) {
	var k z
	switch key.(type) {
	case z:
		k = key.(z)
	case s:
		k = z(key.(s))
	default:
		E("error type", ts(key))
	}
	seed := uint64(6400948604298263857)
	for i := 0; i < len(k); i++ {
		hash = (hash * seed) + uint64(k[i])
	}
	return hash
}

// calc bkdr hash 8 bytes;
func bkz(key any, buf []byte) (zh []byte) {
	var k z
	switch key.(type) {
	case z:
		k = key.(z)
	case s:
		k = z(key.(s))
	default:
		E("error type", ts(key))
	}
	seed := uint64(2036606656180541346)
	hash := u0
	for i := 0; i < len(k); i++ {
		hash = (hash * seed) + uint64(k[i])
	}
	binary.LittleEndian.PutUint64(zh, hash)
	return zh
}

// calc bkdr hash 16 bytes string;
func bks(key any) (hasret s) {
	var k z
	switch key.(type) {
	case z:
		k = key.(z)
	case s:
		k = z(key.(s))
	default:
		E("error type", ts(key))
	}
	seed := uint64(2036606656180541346)
	hash := u0
	for i := 0; i < len(k); i++ {
		hash = (hash * seed) + uint64(k[i])
	}
	return us(hash)
}

func Isrnd(vs []int) (ret []int) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func Usrnd(vs []uint) (ret []uint) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func dsrnd(vs []int64) (ret []int64) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func usrnd(vs []uint64) (ret []uint64) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func tsrnd[T any](vs []T) (ret []T) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

// http request parameter;
func reqp(r *http.Request, name string) string {
	value2 := r.PostFormValue(name)
	if len(value2) > 0 {
		return value2
	}
	result := r.URL.Query().Get(name)
	return result
}

// star match text algorith,;
func sm(expr, str string) bool {
	//*aa*bb*  match   ddfffaadfdfdabbddsaf
	if expr == "*" && str != "" {
		return true
	}
	var expri, i int = 0, 0
	if si(expr, "*") == -1 {
		wls := ssp(expr, " ")
		for _, word := range wls {
			if strings.Index(str, word) == -1 {
				return false
			}
		}
		return true
	}
	for i < len(str) {
		if expr[expri] == '*' {
			expri += 1
			//get expr next text
			textendpos := expri
			for j := expri; j < len(expr); j++ {
				if expr[j] == '*' {
					break
				}
				textendpos += 1
			}
			if textendpos-expri == 0 {
				return true
			}
			//until text in str
			if i == len(str) {
				return false
			}
			bfndtext := false
			for j := i; j < len(str); j++ {
				if str[j:j+(textendpos-expri)] == expr[expri:expri+(textendpos-expri)] {
					i = j + textendpos - expri
					bfndtext = true
					break
				}
			}
			if bfndtext == false {
				return false
			}
			expri = textendpos
			if expri == len(expr) && i < len(str) {
				return false
			}
		} else {
			//get expr next text
			textendpos := expri
			for j := expri; j < len(expr); j++ {
				if expr[j] == '*' {
					break
				}
				textendpos += 1
			}
			if textendpos-expri == 0 {
				return true
			}
			//until text in str
			if str[i:i+(textendpos-expri)] == expr[expri:expri+(textendpos-expri)] {
				i = i + textendpos - expri
				expri = textendpos
				if textendpos == len(expr) {
					if i != len(str) {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	if expri+1 == len(expr) && expr[len(expr)-1] == '*' {
		return true
	}
	if expri != len(expr) {
		return false
	}
	return true
}

// sort dir entrys by name
func sorden(v []fs.DirEntry) (oens []fs.DirEntry) {
	left := 0
	right := len(v) - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && scmp(v[j].Name(), temp.Name()) >= 0 {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && scmp(v[i].Name(), temp.Name()) <= 0 {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		sorden(v[left:p])
	}
	if right-p > 1 {
		sorden(v[p+1 : right+1])
	}
	return v
}

type DirEntryInfo struct {
	die fs.DirEntry
	fi  fs.FileInfo
}

// dir entry list to dir entry file info list
func defi(des []fs.DirEntry) (fis []*DirEntryInfo) {
	for _, die := range des {
		fi, fie := die.Info()
		if fie == nil {
			fis = append(fis, &DirEntryInfo{die: die, fi: fi})
		}
	}
	return fis
}

// sort dir entrys by size
func sorfis(v []*DirEntryInfo) (oens []*DirEntryInfo) {
	left := 0
	right := len(v) - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && v[j].fi.Size() >= temp.fi.Size() {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && v[i].fi.Size() <= temp.fi.Size() {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		sorfis(v[left:p])
	}
	if right-p > 1 {
		sorfis(v[p+1 : right+1])
	}
	return v
}

// sort dir entrys by date
func sorfid(v []*DirEntryInfo) (oens []*DirEntryInfo) {
	left := 0
	right := len(v) - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && v[j].fi.ModTime().Unix() >= temp.fi.ModTime().Unix() {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && v[i].fi.ModTime().Unix() <= temp.fi.ModTime().Unix() {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		sorfid(v[left:p])
	}
	if right-p > 1 {
		sorfid(v[p+1 : right+1])
	}
	return v
}

func appdir() string {
	appdir, _ := filepath.Abs(filepath.Dir(os.Args[0]))
	appdir = strings.Replace(appdir, "\\", "/", -1)
	if appdir[len(appdir)-1] != '/' {
		appdir += "/"
	}
	return appdir
}

func scookies(cookiestr string) (cks []*http.Cookie) {
	cookiels := strings.Split(cookiestr, ";")
	for _, ck := range cookiels {
		ck = strings.Trim(ck, " \r\n\t")
		if strings.Index(ck, "=") != -1 {
			name := ck[:strings.Index(ck, "=")]
			val := ck[strings.Index(ck, "=")+1:]
			cks = append(cks, &http.Cookie{Name: name, Value: val, Domain: "", Path: "/", Expires: time.Now().Add(365 * 24 * time.Hour)})
		}
	}
	return cks
}

func sdsec(v s) time.Duration {
	return time.Duration(sd(v)) * time.Second
}

func sdnano(v s) time.Duration {
	return time.Duration(sd(v)) * time.Nanosecond
}

func sdms(v s) time.Duration {
	return time.Duration(sd(v)) * time.Millisecond
}

func cookiess(cks []*http.Cookie) (cookiestr string) {
	for _, ck := range cks {
		cookiestr += ck.String() + ";"
	}
	return cookiestr
}

func urlctt(url s) (ctt z) {
	post(url, nil, []string{"User-Agent", uagent}, nil, 30*sec, 7200*sec, false, nil, nil, func(data []byte) error {
		ctt = append(ctt, data...)
		return nil
	}, nil, "")
	return ctt
}

// postdata group by name and data,data prefix "file://" is file; name has multi file add prefix "[]"; file data exsample: file://M:/sfsd/dsfdf/dsfdsf
func post(httpurl string, postdata []string, httpsendhead []string, cookie []*http.Cookie, contimeout, datatrantimeout time.Duration, onlyhead bool, checkheadf func(http.Header) bool, outbuf *bytes.Buffer, outf func(data []byte) error, speedf func(bs_sec, percent float64) error, proxyaddr string) (head http.Header, retcookie []*http.Cookie, httpretcode int, redilocation string) {
	if len(postdata)%2 != 0 {
		return http.Header{}, nil, 10, redilocation
	}
	if contimeout <= 0 {
		contimeout = 36500 * 24 * 3600 * time.Second
	}
	if datatrantimeout <= 0 {
		datatrantimeout = 36500 * 24 * 3600 * time.Second
	}
	var client *http.Client = nil
	if proxyaddr != "" {
		proxyURL, _ := url.Parse(proxyaddr)
		client = &http.Client{Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			Dial: func(netw, addr string) (net.Conn, error) {
				c, err := net.DialTimeout(netw, addr, contimeout) //设置建立连接超时
				if err != nil {
					return nil, err
				}
				c.SetDeadline(time.Now().Add(datatrantimeout)) //设置发送接收数据超时
				return c, nil
			},
			Proxy: http.ProxyURL(proxyURL),
		},
		}
	} else {
		client = &http.Client{Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			Dial: func(netw, addr string) (net.Conn, error) {
				c, err := net.DialTimeout(netw, addr, contimeout) //设置建立连接超时
				if err != nil {
					return nil, err
				}
				c.SetDeadline(time.Now().Add(datatrantimeout)) //设置发送接收数据超时
				return c, nil
			},
		},
		}
	}

	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		redilocation = req.URL.String()
		return nil
	}

	// Create buffer
	buf := &bytes.Buffer{} // caveat IMO dont use this for large files, \
	// create a tmpfile and assemble your multipart from there (not tested)
	w := multipart.NewWriter(buf)
	postdatai := 0
	zbuf := make([]byte, 256*1024)
	stepcnt := f0
	for postdatai < len(postdata) {
		if strings.HasPrefix(postdata[postdatai+1], "file://") && fie(postdata[postdatai+1][len("file://"):]) {
			stepcnt += 1
		}
	}
	stepcnt += 1
	stepcur := f0
	for postdatai < len(postdata) {
		if strings.HasPrefix(postdata[postdatai+1], "file://") && fie(postdata[postdatai+1][len("file://"):]) {
			postdata[postdatai+1] = postdata[postdatai+1][len("file://"):]
			// Create file field
			fw, err := w.CreateFormFile(postdata[postdatai], filepath.Base(postdata[postdatai+1])) //这里的file很重要，必须和服务器端的FormFile一致
			if err != nil {
				L("httpost multipart CreateFormFile error:", err)
				return http.Header{}, nil, 11, redilocation
			}
			fd, err := os.Open(postdata[postdatai+1])
			if err != nil {
				L("httpost os.Open Error:", err)
				return http.Header{}, nil, 12, redilocation
			}
			defer fd.Close()
			fdi, fdie := fd.Stat()
			if fdie == nil {
				prems := d0
				prebs := d0
				for i := d0; i < fdi.Size(); i += 256 * 1024 {
					rdl := d(256 * 1024)
					if i+rdl > fdi.Size() {
						rdl = fdi.Size() - i
					}
					_, rde := fd.Read(zbuf[:rdl])
					if rde == nil {
						_, wre := fw.Write(zbuf[:rdl])
						if wre == nil {
							L("httpost upload write to host error:", rde)
							return http.Header{}, nil, 13, redilocation
						}
						if nms()-prems >= 3000 && speedf != nil {
							if speedf(f(i-prebs)/3, 100/stepcnt*stepcur+100/stepcnt*f(i)/f(fdi.Size())) != nil {
								return http.Header{}, nil, 14, redilocation
							}
							prems = nms()
							prebs = i
						}
					} else {
						L("httpost upload read file error:", rde)
						return http.Header{}, nil, 15, redilocation
					}
				}
			}
			stepcur += 1
			speedf(0, 100/stepcnt*stepcur)
		} else {
			//other post data
			w.WriteField(postdata[postdatai], postdata[postdatai+1])
		}
		postdatai += 2
		if postdatai >= len(postdata) {
			break
		}
	}
	// Important if you do not close the multipart writer you will not have a
	// terminating boundry
	w.Close()

	request, err := http.NewRequest("POST",
		httpurl,
		buf)

	if err != nil {
		fmt.Println(err)
		return http.Header{}, nil, 16, redilocation
	}

	//cookie := &http.Cookie{Name: "userId", Value: strconv.Itoa(12345)}
	if cookie != nil {
		for _, ck := range cookie {
			request.AddCookie(ck) //request中添加cookie
		}
	}

	//设置request的header
	request.Header.Set("Content-Type", w.FormDataContentType())
	httpsendheadi := 0
	haveacceptencoding := false
	for httpsendheadi < len(httpsendhead) {
		if httpsendhead[httpsendheadi] == "Accept-Encoding" {
			haveacceptencoding = true
		}
		if httpsendhead[httpsendheadi+1] != "" {
			request.Header.Set(httpsendhead[httpsendheadi], httpsendhead[httpsendheadi+1])
		}
		httpsendheadi += 2
		if httpsendheadi >= len(httpsendhead) {
			break
		}
	}
	if haveacceptencoding == false {
		request.Header.Set("Accept-Encoding", "gzip,deflate")
	}

	response, err := client.Do(request)
	if err != nil {
		fmt.Println(err)
		return http.Header{}, nil, 17, redilocation
	}
	defer client.CloseIdleConnections()
	defer response.Body.Close()
	if checkheadf != nil {
		chrl := checkheadf(response.Header) //map[string][]string
		if chrl == false {
			return response.Header, response.Cookies(), response.StatusCode, redilocation
		}
	}
	if onlyhead {
		return response.Header, response.Cookies(), response.StatusCode, redilocation
	} else {
		if response.Header.Get("Content-Encoding") == "" {
			lengthstr := response.Header.Get("Content-Length")
			if lengthstr == "" {
				prems := d0
				prebs := d0
				i := d0
				for true {
					n, nerr := response.Body.Read(zbuf)
					if outbuf != nil {
						outbuf.Write(zbuf[:n])
					} else if outf != nil {
						wer := outf(zbuf[:n])
						if wer != nil {
							return response.Header, response.Cookies(), 18, redilocation
						}
					}
					i += d(n)
					if n <= 0 {
						if nerr != nil && nerr.Error() != "EOF" {
							L("nerr", n, nerr)
						}
						if speedf != nil {
							speedf(0, 1)
						}
						break
					}
					if nms()-prems >= 3000 && speedf != nil {
						if speedf(f(i-prebs)/3, 100/stepcnt*stepcur) != nil {
							return response.Header, response.Cookies(), 19, redilocation
						}
						prems = nms()
						prebs = i
					}
				}
				return response.Header, response.Cookies(), response.StatusCode, redilocation
			} else {
				length := sd(lengthstr)
				if length != 0 {
					prems := d0
					prebs := d0
					for i := d0; i < length; {
						n, nerr := response.Body.Read(zbuf)
						if outbuf != nil {
							outbuf.Write(zbuf[:n])
						} else if outf != nil {
							wer := outf(zbuf[:n])
							if wer != nil {
								return response.Header, response.Cookies(), 20, redilocation
							}
						}
						i += d(n)
						if n <= 0 {
							if nerr != nil && nerr.Error() != "EOF" {
								L("nerr", n, nerr)
							}
							if speedf != nil {
								speedf(0, 1)
							}
							break
						}
						if nms()-prems >= 3000 && speedf != nil {
							if speedf(f(i-prebs)/3, 100/stepcnt*stepcur+100/stepcnt*f(i)/f(length)) != nil {
								return response.Header, response.Cookies(), 21, redilocation
							}
							prems = nms()
							prebs = i
						}
					}
					return response.Header, response.Cookies(), response.StatusCode, redilocation
				} else {
					prems := d0
					prebs := d0
					i := d0
					for true {
						n, nerr := response.Body.Read(zbuf)
						if outbuf != nil {
							outbuf.Write(zbuf[:n])
						} else if outf != nil {
							wer := outf(zbuf[:n])
							if wer != nil {
								return response.Header, response.Cookies(), 22, redilocation
							}
						}
						i += d(n)
						if n <= 0 {
							if nerr != nil && nerr.Error() != "EOF" {
								L("nerr", n, nerr)
							}
							stepcur += 1
							if speedf != nil {
								speedf(0, 1)
							}
							break
						}
						if nms()-prems >= 3000 && speedf != nil {
							speedf(f(i-prebs)/3, 100/stepcnt*stepcur)
							prems = nms()
							prebs = i
						}
					}
					return response.Header, response.Cookies(), response.StatusCode, redilocation
				}
			}
		} else {
			data, err := ioutil.ReadAll(response.Body)
			if err == nil {
				var undata []byte
				cttenna := strings.ToLower(response.Header.Get("Content-Encoding"))
				switch cttenna {
				case "gzip":
					undata = degz(data, zbuf)
				case "deflate":
					undata = deflate(data, zbuf)
				default:
					if outbuf != nil {
						outbuf.Write(data)
					} else if outf != nil {
						wer := outf(data)
						if wer != nil {
							return response.Header, response.Cookies(), 23, redilocation
						}
					}
					return response.Header, response.Cookies(), 24, redilocation
				}
				if outbuf != nil {
					outbuf.Write(undata)
				} else if outf != nil {
					wer := outf(undata)
					if wer != nil {
						return response.Header, response.Cookies(), 25, redilocation
					}
				}
				return response.Header, response.Cookies(), response.StatusCode, redilocation
			} else {
				return response.Header, response.Cookies(), 26, redilocation
			}
		}
	}
}

// url remove all svript;
func htmlRmScript(pagectt []byte) []byte {
	ind := regexp.MustCompile("(?ism:<noscript[^>]*>.*?</noscript>)").FindIndex(pagectt)
	if len(ind) == 2 {
		pagectt = append(pagectt[0:ind[0]], pagectt[ind[1]:]...)
	}
	for true {
		scriptpos := bytes.Index(pagectt, []byte("<script"))
		if scriptpos != -1 {
			scriptposbackup := scriptpos
			bokbreak := false
			for scriptpos < len(pagectt) {
				if pagectt[scriptpos] == '"' {
					scriptpos += 1
					for scriptpos < len(pagectt) {
						if pagectt[scriptpos] == '\\' {
							scriptpos += 2
						} else if pagectt[scriptpos] != '"' {
							scriptpos += 1
						} else {
							scriptpos += 1
							break
						}
					}
				} else if pagectt[scriptpos] == '\'' {
					scriptpos += 1
					for scriptpos < len(pagectt) {
						if pagectt[scriptpos] == '\\' {
							scriptpos += 2
						} else if pagectt[scriptpos] != '\'' {
							scriptpos += 1
						} else {
							scriptpos += 1
							break
						}
					}
				} else if pagectt[scriptpos] == '`' {
					scriptpos += 1
					for scriptpos < len(pagectt) {
						if pagectt[scriptpos] == '\\' {
							scriptpos += 2
						} else if pagectt[scriptpos] != '`' {
							scriptpos += 1
						} else {
							scriptpos += 1
							break
						}
					}
				} else {
					scriptpos += 1
					if scriptpos+len("</script>") < len(pagectt) && bytes.Compare(pagectt[scriptpos:scriptpos+len("</script>")], []byte("</script>")) == 0 {
						pagectt = append(pagectt[:scriptposbackup], pagectt[scriptpos+len("</script>"):]...)
						bokbreak = true
						break
					}
				}
			}
			if bokbreak == false && scriptpos >= len(pagectt) {
				pagectt = pagectt[:scriptposbackup]
				break
			}
		} else {
			break
		}
	}
	return pagectt
}

// tag_attr_regex:regex group 1 tagname, 2 attrname, 3 attrdata;
// url find tag attribute data;
// return group data:url_no_anchor, tag_name, attrib_name;
func htmlFindAttr(pageurl string, htmlctt_no_script []byte, tag_attr_regex *regexp.Regexp, attrdataurl bool, attrdataf func(string) string, tagattrdata *[][]string) (htmlcttnew []byte) {
	//loop find all tag and attr and data
	maes := tag_attr_regex.FindAllSubmatchIndex(htmlctt_no_script, -1)
	for i := len(maes) - 1; i >= 0; i -= 1 {
		tagname := string(htmlctt_no_script[maes[i][2]:maes[i][3]])
		attrname := string(htmlctt_no_script[maes[i][4]:maes[i][5]])
		urlstr := string(htmlctt_no_script[maes[i][6]:maes[i][7]])
		urlstr = strings.Trim(urlstr, "\r\n\t ")
		if len(urlstr) > 0 {
			ued := -1
			url := ""
			if urlstr[0] == '\'' {
				if strings.Index(urlstr[1:], "'") != -1 {
					ued = strings.Index(urlstr[1:], "'")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], " ") != -1 {
					ued = strings.Index(urlstr[1:], " ")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], ">") != -1 {
					ued = strings.Index(urlstr[1:], ">")
					url = urlstr[1 : ued+1]
				}
			} else if urlstr[0] == '"' {
				if strings.Index(urlstr[1:], "\"") != -1 {
					ued = strings.Index(urlstr[1:], "\"")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], " ") != -1 {
					ued = strings.Index(urlstr[1:], " ")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], ">") != -1 {
					ued = strings.Index(urlstr[1:], ">")
					url = urlstr[1 : ued+1]
				}
			} else {
				if strings.Index(urlstr[1:], " ") != -1 && strings.Index(urlstr[1:], ">") != -1 {
					if strings.Index(urlstr[1:], " ") < strings.Index(urlstr[1:], ">") {
						ued = strings.Index(urlstr[1:], " ")
						url = urlstr[1 : ued+1]
					} else {
						ued = strings.Index(urlstr[1:], ">")
						url = urlstr[1 : ued+1]
					}
				} else if strings.Index(urlstr[1:], " ") != -1 {
					ued = strings.Index(urlstr[1:], " ")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], ">") != -1 {
					ued = strings.Index(urlstr[1:], ">")
					url = urlstr[1 : ued+1]
				}
			}
			if len(url) > 0 {
				if attrdataurl {
					fullurl := paar(url, pageurl)
					if strings.Index(fullurl, "#") != -1 {
						fullurl = fullurl[0:strings.Index(fullurl, "#")]
					}
					*tagattrdata = append(*tagattrdata, []string{fullurl, tagname, attrname})
				} else {
					*tagattrdata = append(*tagattrdata, []string{url, tagname, attrname})
				}

				if attrdataf != nil {
					urllocal := attrdataf(url)
					p(url, urllocal)
					ed := clo(htmlctt_no_script[maes[i][7]:])
					htmlctt_no_script = append(htmlctt_no_script[0:maes[i][6]], z(urlstr[:1]+urllocal+urlstr[ued:])...)
					htmlctt_no_script = append(htmlctt_no_script, ed...)
				}

			}
		}
	}
	return htmlctt_no_script
}

var htmllinksres = []*regexp.Regexp{regexp.MustCompile("(?ism)<\\s*(a)\\s+[^>]*?(href)\\s*=(.*?)<\\s*/\\s*a\\s*>"), regexp.MustCompile("(?ism)<\\s*(img)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(frame)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(iframe)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(source)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(embed)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(object)\\s+[^>]*?(data)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(audio)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(video)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(link)\\s+[^>]*?(href)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(script)\\s+[^>]*?(src)\\s*=([^>]*)>")}

// html get all links;
// return group name order:url_no_anchor, tagname, attrname
func htmllinks(pageurl string, htmlctt_no_script []byte, attrdataf func(s) s) (totalnewurl [][]string, htmlcttnew z) {
	var scriptfindurlre *regexp.Regexp = regexp.MustCompile(`(?ism)document\.location\.href\s*=\s*(['"][^<>\\\\ '"\(\)\n\r\t]+['"])`)
	maes := scriptfindurlre.FindAllSubmatchIndex(htmlctt_no_script, -1)
	for i := len(maes) - 1; i >= 0; i -= 1 {
		mastr := string(htmlctt_no_script[maes[i][2]:maes[i][3]])
		urlstr := strings.Trim(mastr, " \r\n\t")
		urlstr = strings.ReplaceAll(urlstr, "\\/", "/")
		if strings.Index(urlstr, "\n") != -1 {
			continue
		}
		if len(urlstr) >= 512 {
			continue
		}
		urlstr = strings.Trim(urlstr[:], "\r\n\t ")
		if len(urlstr) > 0 {
			if urlstr[0] == '\'' {
				urlstr = urlstr[1:]
				if strings.Index(urlstr, "'") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, "'")]
				} else if strings.Index(urlstr, " ") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, " ")]
				} else if strings.Index(urlstr, ">") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, ">")]
				}
			} else if urlstr[0] == '"' {
				urlstr = urlstr[1:]
				if strings.Index(urlstr, "\"") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, "\"")]
				} else if strings.Index(urlstr, " ") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, " ")]
				} else if strings.Index(urlstr, ">") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, ">")]
				}
			} else {
				if strings.Index(urlstr, " ") != -1 && strings.Index(urlstr, ">") != -1 {
					if strings.Index(urlstr, " ") < strings.Index(urlstr, ">") {
						urlstr = urlstr[0:strings.Index(urlstr, " ")]
					} else {
						urlstr = urlstr[0:strings.Index(urlstr, ">")]
					}
				} else if strings.Index(urlstr, " ") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, " ")]
				} else if strings.Index(urlstr, ">") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, ">")]
				}
			}
			if len(urlstr) > 0 {
				fullurl := paar(urlstr, pageurl)
				if len(fullurl) < 512 && strings.HasPrefix(fullurl, "http://") || strings.HasPrefix(fullurl, "https://") {
					noanchorurl := fullurl
					if strings.Index(noanchorurl, "#") != -1 {
						noanchorurl = noanchorurl[0:strings.Index(noanchorurl, "#")]
					}
					totalnewurl = append(totalnewurl, []string{string(noanchorurl), "script", "document.location.href"})
				}
			}
		}
	}

	for tagreattri := 0; tagreattri < len(htmllinksres); tagreattri += 1 {
		htmlctt_no_script = htmlFindAttr(pageurl, htmlctt_no_script, htmllinksres[tagreattri], true, attrdataf, &totalnewurl)
		tagreattri += 1
		if tagreattri >= len(htmllinksres) {
			break
		}
	}
	return totalnewurl, htmlctt_no_script
}

// name funcs
// name funcs
// name check
func nack(name s) (o bool) {
	return regexp.MustCompile("[_a-zA-Z{Han}][_a-zA-Z{Han}0-9]*").MatchString(name)
}

// name std
func nastd(name s) (o s) {
	o = regexp.MustCompile("[^_a-zA-Z{Han}0-9]*").ReplaceAllString(name, "")
	if cid(o[0]) {
		o = "_" + o
	}
	return o
}

// name encode;
func naen(nameraw string) string {
	var newnbs []byte
	for i := 0; i < len(nameraw); i += 1 {
		if !(nameraw[i] == '_' || nameraw[i] >= 'a' && nameraw[i] <= 'z' || nameraw[i] >= 'A' && nameraw[i] <= 'Z' || nameraw[i] >= '0' && nameraw[i] <= '9') { //}|| nameraw[i] == '\\' || nameraw[i] == '/' || nameraw[i] == '|' || nameraw[i] == ':' || nameraw[i] == '*' || nameraw[i] == '?' || nameraw[i] == '<' || nameraw[i] == '>' {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", nameraw[i]))...)
		} else {
			newnbs = append(newnbs, nameraw[i])
		}
	}
	return string(newnbs)
}

//var filenamestdre *regexp.Regexp = regexp.MustCompile("[ \\r\\t\\n:\\?\\\\\\/\\\"<>\\|\\*]+")

// // name std;
// func nastd(name string) string {
// 	nname := filenamestdre.ReplaceAllString(name, " ")
// 	newname := strings.Trim(nname, " \r\n\t")
// 	newname = strings.TrimRight(nname, ".")
// 	var newnbs []byte
// 	for i := 0; i < len(newname); i += 1 {
// 		if newname[i] >= 0 && newname[i] < 32 || newname[i] == 127 { //}|| newname[i] == '\\' || newname[i] == '/' || newname[i] == '|' || newname[i] == ':' || newname[i] == '*' || newname[i] == '?' || newname[i] == '<' || newname[i] == '>' {
// 			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", newname[i]))...)
// 		} else {
// 			newnbs = append(newnbs, newname[i])
// 		}
// 	}
// 	return strings.Trim(string(newnbs), " \r\n\t")
// }

// url string encode
func urlenc(name string) string {
	newnbs := z{}
	i := 0
	if len(name) > 0 && name[len(name)-1] == '.' {
		name = name[:len(name)-1] + fmt.Sprintf("%%%02x", '.')
	}
	for ; i < len(name); i += 1 {
		if name[i] >= 0 && name[i] < 32 || name[i] == 127 || name[i] == '\\' || name[i] == '/' || name[i] == '|' || name[i] == ':' || name[i] == '*' || name[i] == '?' || name[i] == '<' || name[i] == '>' {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		} else if name[i] == '%' {
			newnbs = append(newnbs, []byte("%%")...)
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	if len(name) > 0 && name[0] == ' ' {
		newnbs = append([]byte("%20"), newnbs[1:]...)
	}
	if len(name)-1 >= 0 && name[len(name)-1] == ' ' {
		newnbs = append(newnbs[:len(newnbs)-1], []byte("%20")...)
	}
	rightdotcnt := 0
	for i := len(newnbs) - 1; i >= 0; i-- {
		if newnbs[i] == '.' {
			rightdotcnt += 1
		} else {
			break
		}
	}
	if rightdotcnt > 0 {
		newnbs = newnbs[:len(newnbs)-rightdotcnt]
		for i := 0; i < rightdotcnt; i++ {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		}
	}
	return string(newnbs)
}

// url string decode
func urldec(name string) string {
	newnbs := []byte{}
	for i := 0; i < len(name); i += 1 {
		if name[i] == '%' {
			if i+1 < len(name) && name[i+1] == '%' {
				newnbs = append(newnbs, '%')
				i += 1
			} else if i+3 <= len(name) {
				hex := name[i+1 : i+3]
				val, vale := strconv.ParseInt(hex, 16, 32)
				if vale == nil {
					newnbs = append(newnbs, byte(val))
					i += 2
				} else {
					newnbs = append(newnbs, '%')
				}
			} else {
				newnbs = append(newnbs, '%')
			}
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	return string(newnbs)
}

// url to file path
func urfp(url s) s {
	ls := ssp(url, "/")
	for i, v := range ls {
		ls[i] = urlenc(v)
	}
	if len(ls) > 0 && ls[len(ls)-1] == "" {
		ls = append(ls, "index.html")
	}
	return strings.Join(ls, "/")
}

// http url 抓取;linksm byte 0 no_download, 1 downloaded;
func httpSpider(linksm map[s]byte, down_url_regex s, savepath s, stop *bool, exist_skip bool) {
	down_url_regexre := regexp.MustCompile(down_url_regex)
	savepath = distd(savepath)
	pret := nsec()
	for true {
		passcnt := 0
		for url, state := range linksm {
			if state != 0 {
				passcnt += 1
				continue
			}
			if nsec()-pret > 10*60 {
				fiwmap(savepath+"wu_spidertask.urls", linksm)
			}
			up := savepath + urfp(url)
			outbf := bytes.NewBuffer(nil)
			trycnt := 0
			speedf := func(bps, pt float64) error {
				p("speed", hs(bps)+"/s", "percent", frs(pt, 2)+"%")
				if stop != nil {
					if *stop == true {
						return errors.New("need stop error")
					}
				}
				return nil
			}
			if exist_skip && fie(up) {
				continue
			}
		retry:
			p("download", url)
			head, _, hcode, _ := post(url, nil, []s{"User-Agent", ua}, nil, D32s, D32m, false, nil, outbf, nil, speedf, "")
			if hcode != 200 {
				if hcode < 100 {
					p("download error code", hcode)
					if stop != nil && *stop {
						break
					}
					time.Sleep(D32s)
					if stop != nil && *stop {
						break
					}
					goto retry
				} else {
					trycnt += 1
					if stop != nil && *stop {
						break
					}
					time.Sleep(D32s)
					if stop != nil && *stop {
						break
					}
					if trycnt < 3 { //<3 3 times;
						goto retry
					}
				}
			}
			p("download html size", len(outbf.Bytes()))
			if sii(head.Get("Content-Type"), "text/html") != -1 {
				p("htmlRmScript")
				outz := htmlRmScript(outbf.Bytes())
				p("htmllinks")
				links, newctt := htmllinks(url, outz, func(v s) s {
					return parelr(v, up)
				})
				p("links count", len(links))
				for _, u := range links {
					if linksm[u[0]] == 0 {
						if down_url_regexre.MatchString(u[0]) {
							linksm[u[0]] = 0
						}
					}
				}
				fiw(up, newctt)
				linksm[url] = 1
				p("html write to file", up)
				break
			} else {
				fiw(up, outbf.Bytes())
				linksm[url] = 1
				p("html write to file", up)
			}
		}
		if stop != nil && *stop {
			break
		}
		if passcnt == len(linksm) {
			break
		} else {
			p("downloaded count", passcnt)
		}
	}
	fiwmap(savepath+"wu_spidertask.urls", linksm)
}

func absI(i I) I {
	if i < 0 {
		return -i
	}
	return i
}

func absd(i d) d {
	if i < 0 {
		return -i
	}
	return i
}

func absd4(i d4) d4 {
	if i < 0 {
		return -i
	}
	return i
}

func absd2(i d2) d2 {
	if i < 0 {
		return -i
	}
	return i
}

func absdd(i dd) dd {
	if i < 0 {
		return -i
	}
	return i
}

// string index insnsitive
func sii(v, f s) int {
	fi := 0
	for i := 0; i < len(v); i += 1 {
		switch absI(I(v[i]) - I(f[fi])) {
		case 0, 32:
			fi += 1
			if fi == len(f) {
				return i + 1 - len(f)
			}
		default:
			fi = 0
		}
	}
	return -1
}

// bytes index insesitive
func zii(v, f s) int {
	fi := 0
	if len(f) > 0 {
		for i := 0; i < len(v); i += 1 {
			switch I(absI(I(v[i]) - I(f[fi]))) {
			case 0, 32:
				fi += 1
				if fi == len(f) {
					return i + 1 - len(f)
				}
			default:
				fi = 0
			}
		}
	}
	return -1
}

// string index insesitive -1 return 0
func sii0(v, f s) int {
	fi := sii(v, f)
	if fi == -1 {
		return 0
	}
	return fi
}

// string index insesitive -1 return find max length
func siim(v, f s) int {
	fi := sii(v, f)
	if fi == -1 {
		return len(f)
	}
	return fi
}

// encode url data;
func uden(urldara string) string {
	for i := len(urldara) - 1; i >= 0; i-- {
		if urldara[i] >= 0 && urldara[i] <= 32 || urldara[i] >= 128 || urldara[i] == '/' || urldara[i] == '\\' || urldara[i] == ':' || urldara[i] == '?' || urldara[i] == '"' || urldara[i] == '%' || urldara[i] == '&' || urldara[i] == '=' || urldara[i] == '$' || urldara[i] == '#' || urldara[i] == '^' || urldara[i] == '{' || urldara[i] == '}' || urldara[i] == ',' || urldara[i] == ';' || urldara[i] == '+' {
			urldara = urldara[:i] + "%" + fmt.Sprintf("%02x", urldara[i]) + urldara[i+1:]
		}
	}
	return urldara
}

// decode url data
func udde(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '%' && i+3 <= len(name) && (name[i+1] >= '0' && name[i+1] <= '9' || name[i+1] >= 'a' && name[i+1] <= 'f' || name[i+1] >= 'A' && name[i+1] <= 'F') && (name[i+2] >= '0' && name[i+2] <= '9' || name[i+2] >= 'a' && name[i+2] <= 'f' || name[i+2] >= 'A' && name[i+2] <= 'F') {
			val, vale := strconv.ParseInt(name[i : i+3][1:], 16, 32)
			if vale == nil {
				name = name[:i] + string([]byte{byte(val)}) + name[i+3:]
			}
		}
	}
	return name
}

// url std;
func ustd(url string) string {
	url = url[:sim(url, "#")]
	p0 := si(url, "://")
	if p0 != -1 {
		p1 := si(url[p0+3:], "/")
		if p1 == -1 {
			return slo(url[:p0+3]) + slo(url) + "/"
		} else {
			return slo(url[:p0+3]) + slo(url[p0+3:][:p1]) + regexp.MustCompile("[/]+").ReplaceAllString(url[p0+3:][p1:], "/")
		}
	} else {
		p1 := si(url, "/")
		if p1 == -1 {
			return "https://" + slo(url) + "/"
		} else {
			return "https://" + slo(url[:p1]) + regexp.MustCompile("[/]+").ReplaceAllString(url[p1:], "/")
		}
	}
}

// url home;
func uho(url string) string {
	url = url[:sim(url, "#")]
	p0 := si(url, "://")
	if p0 != -1 {
		p1 := si(url[p0+3:], "/")
		if p1 == -1 {
			return slo(url[:p0+3]) + slo(url) + "/"
		} else {
			return slo(url[:p0+3]) + slo(url[p0+3:][:p1+1])
		}
	} else {
		p1 := si(url, "/")
		if p1 == -1 {
			return "https://" + slo(url) + "/"
		} else {
			return "https://" + slo(url[:p1+1])
		}
	}
}

// get ip v4 string;
func ip(a any) s {
	switch a.(type) {
	case s:
		return regexp.MustCompile("[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}").FindString(a.(s))
	case z:
		return regexp.MustCompile("[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}").FindString(s(a.(z)))
	case u4:
		return fmt.Sprintf("%d.%d.%d.%d", itg[u4](a.(u4), 0, 8), itg[u4](a.(u4), 8, 8), itg[u4](a.(u4), 16, 8), itg[u4](a.(u4), 24, 8))
	default:
		E("type error:", ts(a))
	}
	return ""
}

// encode base64;
func b64(a any) s {
	switch a.(type) {
	case s:
		base64.StdEncoding.EncodeToString([]byte(a.(s)))
	case z:
		base64.StdEncoding.EncodeToString([]byte(a.(z)))
	default:
		E("type error", ts(a))
	}
	return ""
}

// decode base64
func d64(a any) s {
	switch a.(type) {
	case s:
		base64.StdEncoding.DecodeString(a.(s))
	case z:
		base64.StdEncoding.DecodeString(s(a.(z)))
	default:
		E("type error", ts(a))
	}
	return ""
}

// append many; as best not in one list avoid cover data error;
func am[T any](v []T, as ...any) []T {
	for _, a := range as {
		switch a.(type) {
		case T:
			v = append(v, a.(T))
		case []T:
			v = append(v, a.([]T)...)
		default:
			E("type error:", ts(a))
		}
	}
	return v
}

// append many new; as best not in one list avoid cover data error;
func amn[T any](v []T, as ...any) []T {
	l := len(v)
	for _, a := range as {
		switch a.(type) {
		case T:
			l += 1
		case []T:
			l += len(a.([]T))
		default:
			E("type error:", ts(a))
		}
	}
	n := make([]T, l)
	n = n[:0]
	n = append(n, v...)
	for _, a := range as {
		switch a.(type) {
		case T:
			n = append(n, a.(T))
		case []T:
			n = append(n, a.([]T)...)
		default:
			E("type error:", ts(a))
		}
	}
	return n
}

// bytes append many; as best not in one list avoid cover data error;
func zam(v []byte, as ...any) (ret []byte) {
	for _, a := range as {
		switch a.(type) {
		case byte:
			v = append(v, a.(byte))
		case []byte:
			v = append(v, a.([]byte)...)
		case string:
			v = zam(v, z(a.(string)))
		case rune:
			rn := s([]rune{a.(rune)})
			v = zam(v, z(rn))
		case int8:
			v = zam(v, byte(a.(int8)))
		case int16:
			v = zam(v, byte(a.(int16)>>8), byte(a.(int16)>>0))
		case int64:
			v = zam(v, byte(a.(int16)>>56), byte(a.(int16)>>48), byte(a.(int16)>>40), byte(a.(int16)>>32), byte(a.(int16)>>24), byte(a.(int16)>>16), byte(a.(int16)>>8), byte(a.(int16)>>0))
		case uint16:
			v = zam(v, byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		case uint32:
			v = zam(v, byte(a.(uint32)>>24), byte(a.(uint32)>>16), byte(a.(uint32)>>8), byte(a.(uint32)>>0))
		case uint64:
			v = zam(v, byte(a.(uint64)>>56), byte(a.(uint64)>>48), byte(a.(uint64)>>40), byte(a.(uint64)>>32), byte(a.(uint64)>>24), byte(a.(uint64)>>16), byte(a.(uint64)>>8), byte(a.(uint64)>>0))
		case bool:
			if a.(bool) {
				v = append(v, 1)
			} else {
				v = append(v, 0)
			}
		case float32:
			u4 := math.Float32bits(a.(float32))
			v = zam(v, byte(u4>>24), byte(u4>>16), byte(u4>>8), byte(u4>>0))
		case float64:
			u8 := math.Float64bits(a.(float64))
			v = zam(v, byte(u8>>56), byte(u8>>48), byte(u8>>40), byte(u8>>32), byte(u8>>24), byte(u8>>16), byte(u8>>8), byte(u8>>0))
		default:
			E("type error:", ts(a))
		}
	}
	return v
}

// qick set
type set[T any] struct {
	It []T
}

// new set;
func newqset[T any]() *set[T] {
	qs := &set[T]{}
	return qs
}

// new set values
func newqsetv[T any](values ...T) *set[T] {
	qs := &set[T]{It: values}
	return qs
}

// unique insert
func (qs *set[T]) Insert(cmpf func(a T, b T) int, values ...T) (oqs *set[T]) {
	for _, value := range values {
		if len(qs.It) == 0 {
			qs.It = []T{value}
			continue
		}
		start := 0
		end := len(qs.It) - 1
		cur := end / 2
		for true {
			cmpr := cmpf(value, qs.It[cur])
			if cmpr < 0 {
				end = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2-1 >= start {
						cur = cur2 - 1
						end = cur
					} else {
						qs.It = append(qs.It[:cur*1+1], qs.It[cur*1:]...)
						qs.It[cur*1] = value
						goto insend
					}
				} else {
					cur = cur2
				}
			} else if cmpr > 0 {
				start = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2+1 <= end {
						cur = cur2 + 1
						start = cur
					} else {
						if (cur+1)*1+1 <= len(qs.It) {
							qs.It = append(qs.It[:(cur+1)*1+1], qs.It[(cur+1)*1:]...)
							qs.It[(cur+1)*1] = value
						} else {
							qs.It = append(qs.It, value)
						}
						goto insend
					}
				} else {
					cur = cur2
				}
			} else {
				goto insend
			}
		}
	insend:
	}
	return qs
}

func (qs *set[T]) Remove(cmpf func(a T, b T) int, values ...T) (oqs *set[T]) {
	for _, value := range values {
		if len(qs.It) == 0 {
			break
		}
		start := 0
		end := len(qs.It) - 1
		cur := end / 2
		for cur < len(qs.It) {
			cmpr := cmpf(value, qs.It[cur])
			if cmpr < 0 {
				end = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2-1 >= start {
						cur = cur2 - 1
						end = cur
					} else {
						goto rmend
					}
				} else {
					cur = cur2
				}
			} else if cmpr > 0 {
				start = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2+1 <= end {
						cur = cur2 + 1
						start = cur
					} else {
						goto rmend
					}
				} else {
					cur = cur2
				}
			} else {
				qs.It = append(qs.It[:cur], qs.It[cur+1:]...)
				goto rmend
			}
		}
	rmend:
	}
	return qs
}

func (qs *set[T]) Index(cmpf func(a T, b T) int, value T) (index int) {
	index = -1
	start := 0
	end := len(qs.It) - 1
	cur := end / 2
	for cur < len(qs.It) {
		cmpr := cmpf(value, qs.It[cur])
		if cmpr < 0 {
			end = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2-1 >= start {
					cur = cur2 - 1
					end = cur
				} else {
					return -1
				}
			} else {
				cur = cur2
			}
		} else if cmpr > 0 {
			start = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2+1 <= end {
					cur = cur2 + 1
					start = cur
				} else {
					return -1
				}
			} else {
				cur = cur2
			}
		} else {
			return cur
		}
	}
	return index
}

func (qs *set[T]) IndexFloor(cmpf func(a T, b T) int, value T) (index int, beq bool) {
	index = -1
	start := 0
	end := len(qs.It) - 1
	cur := end / 2
	for cur < len(qs.It) {
		cmpr := cmpf(value, qs.It[cur])
		if cmpr < 0 {
			end = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2-1 >= start {
					cur = cur2 - 1
					end = cur
				} else {
					return cur - 1, false
				}
			} else {
				cur = cur2
			}
		} else if cmpr > 0 {
			start = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2+1 <= end {
					cur = cur2 + 1
					start = cur
				} else {
					return cur, false
				}
			} else {
				cur = cur2
			}
		} else {
			return cur, true
		}
	}
	return index, beq
}

func (qs *set[T]) IndexCeiling(cmpf func(a T, b T) int, value T) (index int, beq bool) {
	index = -1
	start := 0
	end := len(qs.It) - 1
	cur := end / 2
	for cur < len(qs.It) {
		cmpr := cmpf(value, qs.It[cur])
		if cmpr < 0 {
			end = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2-1 >= start {
					cur = cur2 - 1
					end = cur
				} else {
					return cur, false
				}
			} else {
				cur = cur2
			}
		} else if cmpr > 0 {
			start = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2+1 <= end {
					cur = cur2 + 1
					start = cur
				} else {
					return cur + 1, false
				}
			} else {
				cur = cur2
			}
		} else {
			return cur, true
		}
	}
	return index, beq
}

func (qs *set[T]) Clear() {
	if qs != nil {
		qs.It = nil
	}
}

//cmap char map key value;

type cmap[V any] struct {
	Root *set[*qmitem[V]]
}

type qmitem[V any] struct {
	ek []byte
	v  V
	bv bool
	i  *set[*qmitem[V]]
}

func qmitemcmp[V any](a, b *qmitem[V]) int {
	if a.ek[0] < b.ek[0] {
		return -1
	} else if a.ek[0] > b.ek[0] {
		return 1
	} else {
		return 0
	}
}

// string same count
func ssc(a, b []byte) (nsame int) {
	al := 0
	bl := 0
	for true {
		if al >= len(a) {
			return nsame
		}
		if bl >= len(b) {
			return nsame
		}
		if a[al] == b[bl] {
			nsame += 1
			al += 1
			bl += 1
		} else {
			return nsame
		}
	}
	return nsame
}

func newcmap[V any]() *cmap[V] {
	w := &cmap[V]{}
	w.Root = newqset[*qmitem[V]]()
	return w
}

func (w *cmap[V]) Put(kb z, val V) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(qmitemcmp, &qmitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			cur.Insert(qmitemcmp, &qmitem[V]{ek: ke, v: val, bv: true, i: nil})
			return nil
		} else {
			sn := ssc(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					cur.It[i].v = val
					cur.It[i].bv = true
					return nil
				} else {
					ke = ke[sn:]
					if cur.It[i].i == nil {
						cur.It[i].i = newqsetv(&qmitem[V]{ek: ke, v: val, bv: true, i: nil})
						return nil
					}
					cur = cur.It[i].i
				}
			} else {
				if sn == len(ke) {
					on := &qmitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					cur.It[i].ek = cur.It[i].ek[:sn]
					cur.It[i].v = val
					cur.It[i].bv = true
					cur.It[i].i = newqsetv(on)
					return nil
				} else if sn < len(ke) {
					on := &qmitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					nn := &qmitem[V]{ek: ke[sn:], v: val, bv: true, i: nil}
					cur.It[i].ek = cur.It[i].ek[:sn]
					var df V
					cur.It[i].v = df
					cur.It[i].bv = false
					if bytes.Compare(on.ek, nn.ek) < 0 {
						cur.It[i].i = newqsetv(on, nn)
					} else {
						cur.It[i].i = newqsetv(nn, on)
					}
					return nil
				}
			}
		}
	}
	return errors.New("put data fail")
}

func (w *cmap[V]) MustGet(key z) (val V) {
	v, _ := w.Get(key)
	return v
}

func (w *cmap[V]) Get(kb z) (val V, er error) {
	if len(kb) == 0 {
		return val, errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(qmitemcmp, &qmitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return val, errors.New("not found")
		} else {
			sn := ssc(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return cur.It[i].v, nil
					} else {
						return val, errors.New("not found")
					}
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							return val, errors.New("not found")
						}
						cur = cur.It[i].i
					} else {
						return val, errors.New("not found")
					}
				}
			} else {
				return val, errors.New("not found")
			}
		}
	}
	return val, errors.New("not found")
}

func (w *cmap[V]) Del(kb z) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(qmitemcmp, &qmitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return errors.New("not found")
		} else {
			sn := ssc(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						if cur.It[i].i == nil {
							cur.It = cur.Remove(qmitemcmp, cur.It[i]).It
							return nil
						} else {
							var df V
							cur.It[i].v = df
							cur.It[i].bv = false
							return nil
						}
					} else {
						return errors.New("not found")
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			} else {
				return errors.New("not found")
			}
		}
	}
	return errors.New("not found")
}

func (w *cmap[V]) Exist(kb z) bool {
	if len(kb) == 0 {
		return false
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(qmitemcmp, &qmitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := ssc(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return true
					} else {
						return false
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			}
		}
	}
	return false
}

// get max key invoke Prev after Floor(maxv);
func (w *cmap[V]) Floor(kb z) *cmiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*cmiterp[V]
	for true {
		i, beq := cur.IndexFloor(qmitemcmp, &qmitem[V]{ek: []byte{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &cmiterp[V]{qs: cur, i: i})
				if cur.It[i].i == nil {
					return newcmiter[V](w, ip, cur.It[i].bv)
				} else {
					it := newcmiter[V](w, ip, false)
					it.prevMax()
					if len(it.ip)-1 >= 0 && it.ip[len(it.ip)-1].i >= 0 && it.ip[len(it.ip)-1].i == len(it.ip[len(it.ip)-1].qs.It) {
						if len(ip)-1 > 0 && i+1 < len(cur.It) {
							ip = ip[:len(ip)-1]
							i += 1
							ip = append(ip, &cmiterp[V]{qs: cur, i: i})
							it := newcmiter[V](w, ip, false)
							return it
						}
					}
					return it
				}
			} else {
				if len(ip)-1 >= 0 && ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv {
					return newcmiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
				}
				return newcmiter[V](w, ip, false)
			}
		} else {
			sn := ssc(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &cmiterp[V]{qs: cur, i: i})
					return newcmiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &cmiterp[V]{qs: cur, i: i})
							return newcmiter[V](w, ip, cur.It[i].bv)
						}
						ip = append(ip, &cmiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				if bytes.Compare(cur.It[i].ek, ke) > 0 {
					if i-1 >= 0 {
						i -= 1
						ip = append(ip, &cmiterp[V]{qs: cur, i: i})
						if ip[len(ip)-1].qs.It[ip[len(ip)-1].i].i == nil {
							return newcmiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
						} else {
							it := newcmiter[V](w, ip, false)
							it.prevMax()
							return it
						}
					} else {
						ip = append(ip, &cmiterp[V]{qs: cur, i: i})
						return newcmiter[V](w, ip, false)
					}
				} else {
					ip = append(ip, &cmiterp[V]{qs: cur, i: i})
					it := newcmiter[V](w, ip, false)
					it.prevMax()
					return it
				}
				return nil
			}
		}
	}
	return nil
}

// get max key invoke Next after Ceiling(minv);
func (w *cmap[V]) Ceiling(key z) *cmiter[V] {
	kb := w.KeyToBytes(key)
	cur := w.Root
	ke := kb
	var ip []*cmiterp[V]
	if len(kb) == 0 {
		if len(cur.It) > 0 {
			ip = append(ip, &cmiterp[V]{qs: w.Root, i: 0})
			return newcmiter[V](w, ip, cur.It[0].bv)
		} else {
			return nil
		}
	}
	for true {
		i, beq := cur.IndexCeiling(qmitemcmp, &qmitem[V]{ek: []byte{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &cmiterp[V]{qs: cur, i: i})
				return newcmiter[V](w, ip, cur.It[i].bv)
			} else {
				return nil
			}
		} else {
			sn := ssc(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &cmiterp[V]{qs: cur, i: i})
					return newcmiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &cmiterp[V]{qs: cur, i: i})
							return newcmiter[V](w, ip, false)
						}
						ip = append(ip, &cmiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *cmap[V]) Prematch(key z) *cmpiter[V] {
	kb := w.KeyToBytes(key)
	return w.PrematchBytes(kb)
}

func (w *cmap[V]) PrematchBytes(kb []byte) *cmpiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*cmiterp[V]
	for true {
		if len(ke) == 0 {
			return nil
		}
		i := cur.Index(qmitemcmp, &qmitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return nil
		} else {
			sn := ssc(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ip = append(ip, &cmiterp[V]{qs: cur, i: i})
					ke = ke[sn:]
					return newcmpiter[V](w, ke, ip)
				} else {
					if cur.It[i].i != nil {
						ip = append(ip, &cmiterp[V]{qs: cur, i: i})
						ke = ke[sn:]
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *cmap[V]) KeyToBytes(k z) []byte {
	tpn := reflect.TypeOf(k).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(k).Int()
		vb := make([]byte, reflect.TypeOf(k).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(k).Uint()
		vb := make([]byte, reflect.TypeOf(k).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(k).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(k).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(k).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(k).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(k).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(k).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(k).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(k).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(k).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(k).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(k).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(k).Bytes()
		return []byte(v)
	default:
		fmt.Println(tpn)
		//return w.K2B(k)
	}
	return nil
}

func (w *cmap[V]) KeyFromBytes(b []byte) (k z) {
	tpn := reflect.TypeOf(k).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(u))
			return k
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(u))
			return k
		}
	case "uint":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(u))
			return k
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(u))
			return k
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(b[0]))
			return k
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(b[0]))
			return k
		}
	case "int16":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(u))
			return k
		}
	case "uint16":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(u))
			return k
		}
	case "int32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(u))
			return k
		}
	case "uint32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(u))
			return k
		}
	case "int64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(u))
			return k
		}
	case "uint64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(u))
			return k
		}
	case "float32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetFloat(float64(math.Float32frombits(u)))
			return k
		}
	case "float64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetFloat(math.Float64frombits(u))
			return k
		}
	case "string":
		v := reflect.ValueOf(&k).Elem()
		v.SetString(string(b))
		return k
	case "[]uint8":
		v := reflect.ValueOf(&k).Elem()
		v.SetBytes(b)
		return k
	default:
		fmt.Println(tpn)
		//return w.B2K(b)
	}
	return k
}

func (w *cmap[V]) ValToBytes(v V) []byte {
	tpn := reflect.TypeOf(v).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(v).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(v).Bytes()
		return []byte(v)
	default:
		var bf bytes.Buffer
		je := gob.NewEncoder(&bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic(tpn)
		}
	}
	return nil
}

func (w *cmap[V]) ValFromBytes(b []byte) (ov V) {
	tpn := reflect.TypeOf(ov).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case "int16":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint16":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "float32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(u)))
			return ov
		}
	case "float64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(u))
			return ov
		}
	case "string":
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case "[]uint8":
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			panic("type error")
		}
	}
	return ov
}

func (w *cmap[V]) Keys() (ks []z) {
	var k z
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		ks = append(ks, it.Key())
	}
	return ks
}

func (w *cmap[V]) Range(itf func(k z) bool) {
	var k z
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		if itf(it.Key()) == false {
			break
		}
	}
}

func (w *cmap[V]) Clear() {
	if w != nil {
		w.Root.Clear()
	}
}

func (w *cmap[V]) ToFile(file string, val2bsf func(v V) []byte) error {
	sf, sfe := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if sfe == nil {
		var b []byte
		w.dirIter(w.Root, &b, val2bsf, sf)
		if len(b) > 0 {
			b2 := enflate(b, 1, nil)
			sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
			sf.Write(b2)
		}
		sf.Close()
	}
	return sfe
}

func (w *cmap[V]) dirIter(dir *set[*qmitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *os.File) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, dir.It[i].ek...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *cmap[V]) FromFile(file string, bs2valf func([]byte) V) (er error) {
	sf, sfe := os.OpenFile(file, os.O_RDONLY, 0666)
	if sfe == nil {
		buf := make([]byte, 128*1024*1024)
		rdn, rde := sf.Read(buf[:4])
		if rde != nil {
			return rde
		}
		buf2 := buf[:rdn]
		le := binary.BigEndian.Uint32(buf2[:4])
		rdn, rde = sf.Read(buf[:le])
		if rde != nil {
			return rde
		}
		buf3 := deflate(buf[:le], nil)
		buf3i := 0
		var getqs func(qs *set[*qmitem[V]]) error
		getqs = func(qs *set[*qmitem[V]]) error {
			if buf3i >= len(buf3) {
				rdn, rde := sf.Read(buf[:4])
				if rde != nil {
					return rde
				}
				buf2 := buf[:rdn]
				le := binary.BigEndian.Uint32(buf2[:4])
				rdn, rde = sf.Read(buf[:le])
				if rde != nil {
					return rde
				}
				buf3 = deflate(buf[:le], nil)
				buf3i = 0
			}
			itcnt := int(buf3[buf3i]) + 1
			buf3i += 1
			for i := 0; i < itcnt; i += 1 {
				ekl := int(buf3[buf3i])
				ek := buf3[buf3i+1 : buf3i+1+ekl]
				var bv bool
				if buf3[buf3i+1+ekl]&1 != 0 {
					bv = true
				}
				var vi *set[*qmitem[V]]
				if buf3[buf3i+1+ekl]&0b10 != 0 {
					vi = newqset[*qmitem[V]]()
				}
				vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
				vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
				var v V
				if bs2valf != nil {
					v = bs2valf(vb)
				} else {
					v = w.ValFromBytes(vb)
				}
				on := &qmitem[V]{ek: clo(ek), v: v, bv: bv, i: vi}
				qs.It = append(qs.It, on)
				buf3i += 1 + ekl + 4 + vbl
			}
			for k := 0; k < itcnt; k += 1 {
				if qs.It[k].i != nil {
					getqs(qs.It[k].i)
				}
			}
			return nil
		}
		er = getqs(w.Root)

		sf.Close()
	}
	return sfe
}

func (w *cmap[V]) ToBytes(val2bsf func(v V) []byte) (obs []byte) {
	var sf bytes.Buffer
	var b []byte
	if w == nil {
		return nil
	}
	w.dirIter2(w.Root, &b, val2bsf, &sf)
	if len(b) > 0 {
		b2 := enflate(b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
	}
	return sf.Bytes()
}

func (w *cmap[V]) dirIter2(dir *set[*qmitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *bytes.Buffer) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, dir.It[i].ek...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter2(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *cmap[V]) FromBytes(buf []byte, bs2valf func([]byte) V) (er error) {
	if w == nil {
		return nil
	}
	le := binary.BigEndian.Uint32(buf[:4])
	buf3 := deflate(buf[4:4+le], nil)
	bufi := 4 + int(le)
	buf3i := 0
	var getqs func(qs *set[*qmitem[V]]) error
	getqs = func(qs *set[*qmitem[V]]) error {
		if buf3i >= len(buf3) {
			if bufi+4 >= len(buf) {
				return nil
			}
			le := binary.BigEndian.Uint32(buf[bufi : bufi+4])
			buf3 = deflate(buf[bufi+4:bufi+4+int(le)], nil)
			bufi += 4 + int(le)
			buf3i = 0
		}
		itcnt := int(buf3[buf3i]) + 1
		buf3i += 1
		for i := 0; i < itcnt; i += 1 {
			ekl := int(buf3[buf3i])
			ek := buf3[buf3i+1 : buf3i+1+ekl]
			var bv bool
			if buf3[buf3i+1+ekl]&1 != 0 {
				bv = true
			}
			var vi *set[*qmitem[V]]
			if buf3[buf3i+1+ekl]&0b10 != 0 {
				vi = newqset[*qmitem[V]]()
			}
			vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
			vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
			var v V
			if bs2valf != nil {
				v = bs2valf(vb)
			} else {
				v = w.ValFromBytes(vb)
			}
			on := &qmitem[V]{ek: clo(ek), v: v, bv: bv, i: vi}
			qs.It = append(qs.It, on)
			buf3i += 1 + ekl + 4 + vbl
		}
		for k := 0; k < itcnt; k += 1 {
			if qs.It[k].i != nil {
				getqs(qs.It[k].i)
			}
		}
		return nil
	}
	er = getqs(w.Root)
	return er
}

type cmiterp[V any] struct {
	qs *set[*qmitem[V]]
	i  int
}

type cmiter[V any] struct {
	w      *cmap[V]
	ip     []*cmiterp[V]
	firstv bool
}

func newcmiter[V any](w *cmap[V], ip []*cmiterp[V], firstv bool) *cmiter[V] {
	ir := &cmiter[V]{w: w, ip: ip, firstv: firstv}
	return ir
}

func (ir *cmiter[V]) IsValid() bool {
	if ir.ip != nil && len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *cmiter[V]) Key() (k z) {
	kb := []byte{}
	for _, i := range ir.ip {
		kb = append(kb, []byte(i.qs.It[i.i].ek)...)
	}
	return ir.w.KeyFromBytes(kb)
}

func (ir *cmiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *cmiter[V]) Next() (b bool) {
	//small to large
	if ir == nil {
		return false
	}
	if ir.firstv {
		ir.firstv = false
		return true
	}
p0:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) {
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i == nil {
		p1:
			if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i+1 < len(ir.ip[len(ir.ip)-1].qs.It) {
				ir.ip[len(ir.ip)-1].i += 1
				if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == false {
					if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
						qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
						if len(qs.It) > 0 {
							ir.ip = append(ir.ip, &cmiterp[V]{qs: qs, i: 0})
							if ir.IsValid() {
								return true
							} else {
								goto p0
							}
						} else {
							ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
							goto p1
						}
					} else {
						goto p1
					}
				} else {
					return true
				}
			} else {
				if len(ir.ip)-1 < 0 {
					return false
				}
				ir.ip = ir.ip[:len(ir.ip)-1]
				goto p1
			}
		} else {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &cmiterp[V]{qs: qs, i: 0})
				if ir.IsValid() {
					return true
				} else {
					goto p0
				}
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p0
			}
		}
	}
	return false
}

func (ir *cmiter[V]) Prev() (b bool) {
	if ir == nil {
		return false
	}
	//large to small
	if ir.firstv {
		ir.firstv = false
		return true
	}
p1:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i-1 >= 0 {
		ir.ip[len(ir.ip)-1].i -= 1
	p2:
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &cmiterp[V]{qs: qs, i: len(qs.It) - 1})
				goto p2
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p2
			}
		} else {
			if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == true {
				return true
			} else {
				goto p1
			}
		}
	} else {
		if len(ir.ip)-1 < 0 {
			return false
		}
		ir.ip = ir.ip[:len(ir.ip)-1]
		if ir.IsValid() {
			return true
		}
		goto p1
	}
	return false
}

func (ir *cmiter[V]) prevMax() (b bool) {
p2:
	if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
		qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
		if len(qs.It) > 0 {
			ir.ip = append(ir.ip, &cmiterp[V]{qs: qs, i: len(qs.It) - 1})
			goto p2
		} else {
			ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
			goto p2
		}
	}
	if len(ir.ip) > 0 {
		ir.ip[len(ir.ip)-1].i += 1
	}
	return true
}

type cmpiter[V any] struct {
	w  *cmap[V]
	ip []*cmiterp[V]
	ke []byte
	bf bool
}

func newcmpiter[V any](w *cmap[V], ke []byte, ip []*cmiterp[V]) *cmpiter[V] {
	ir := &cmpiter[V]{w: w, ke: ke, ip: ip}
	return ir
}

func (ir *cmpiter[V]) IsValid() bool {
	if ir.ip != nil && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *cmpiter[V]) Key() (k z) {
	kb := []byte{}
	for _, i := range ir.ip {
		kb = append(kb, []byte(i.qs.It[i.i].ek)...)
	}
	return ir.w.KeyFromBytes(kb)
}

func (ir *cmpiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *cmpiter[V]) Next() (b bool) {
	if ir == nil || len(ir.ip)-1 < 0 {
		return false
	}
	if ir.bf == false {
		ir.bf = true
		if ir.IsValid() {
			return true
		}
	}
	cur := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
	if cur == nil {
		return false
	}
	for len(ir.ke) > 0 {
		i := cur.Index(qmitemcmp[V], &qmitem[V]{ek: []byte{ir.ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := ssc(ir.ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ir.ip = append(ir.ip, &cmiterp[V]{qs: cur, i: i})
					ir.ke = ir.ke[sn:]
					return true
				} else {
					if cur.It[i].i != nil {
						ir.ip = append(ir.ip, &cmiterp[V]{qs: cur, i: i})
						ir.ke = ir.ke[sn:]
						cur = cur.It[i].i
					} else {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	return false
}

// console scan multiple lines;
func csml() (newyin []string) {
	var binblock, binb2 bool
	scanner := bufio.NewScanner(os.Stdin)
	prefix := ""
	for scanner.Scan() {
		st := scanner.Text()
		//fmt.Println(st)
		if binblock == false && strings.Trim(st, " \r\n\t") == "" {
			break
		}
		if binblock {
			newyin[len(newyin)-1] += st
		} else if binb2 {
			newyin[len(newyin)-1] += st
		} else {
			newyin = append(newyin, st)
		}

		for i := 0; i < len(st); i++ {
			if binb2 == false {
				if binblock == false && st[i] == '"' {
					binblock = true
				} else if st[i] == '\\' {
					i += 1
				} else if binblock == true && st[i] == '"' {
					binblock = false
				}
			}
			if binblock == false {
				if binb2 == false && st[i] == '`' {
					binb2 = true
				} else if st[i] == '\\' {
					i += 1
				} else if binb2 == true && st[i] == '`' {
					binb2 = false
				}
			}
		}
		prefix = ""
		for i := 0; i < len(st); i += 1 {
			if st[i] == '\t' {
				prefix += "\t"
			}
		}
		robotgo.TypeStr(prefix)

	}
	if binblock {
		LP("quote miss right '\"'", newyin)
	}
	if binb2 {
		LP("quote miss right \"`\"", newyin)
	}
	return newyin
}

func cnt(v any, f any) (cnt int) {
	var v0 z
	var f0 z
	switch v.(type) {
	case z:
		v0 = v.(z)
	case s:
		v0 = z(v.(s))
	case rune:
		v0 = z(s([]rune{v.(rune)}))
	case byte:
		v0 = []byte{v.(byte)}
	default:
		E("type error", ts(v))
	}
	switch f.(type) {
	case z:
		f0 = f.(z)
	case s:
		f0 = z(f.(s))
	case rune:
		f0 = z(s([]rune{f.(rune)}))
	case byte:
		f0 = []byte{f.(byte)}
	default:
		E("type error", ts(f))
	}

	fi := 0
	if len(f0) > 0 {
		for i := 0; i < len(v0); i += 1 {
			if v0[i] == f0[fi] {
				fi += 1
				if fi == len(f0) {
					cnt += 1
					fi = 0
				}
			}
		}
	}
	return cnt
}

// string has sub string
func has(v any, f any) (cnt bool) {
	var v0 z
	var f0 z
	switch v.(type) {
	case z:
		v0 = v.(z)
	case s:
		v0 = z(v.(s))
	case rune:
		v0 = z(s([]rune{v.(rune)}))
	case byte:
		v0 = []byte{v.(byte)}
	default:
		E("type error", ts(v))
	}
	switch f.(type) {
	case z:
		f0 = f.(z)
	case s:
		f0 = z(f.(s))
	case rune:
		f0 = z(s([]rune{f.(rune)}))
	case byte:
		f0 = []byte{f.(byte)}
	default:
		E("type error", ts(f))
	}

	fi := 0
	if len(f0) > 0 {
		for i := 0; i < len(v0); i += 1 {
			switch absI(I(v0[i]) - I(f0[fi])) {
			case 0, 32:
				fi += 1
				if fi == len(f0) {
					return true
				}
			default:
				fi = 0
			}
		}
	}
	return false
}

// string or bytes prefix char or bytes or string count;
func pc(v any, f any) (cnt int) {
	var v0 z
	var f0 z
	switch v.(type) {
	case z:
		v0 = v.(z)
	case s:
		v0 = z(v.(s))
	case rune:
		v0 = z(s([]rune{v.(rune)}))
	case byte:
		v0 = []byte{v.(byte)}
	default:
		E("type error", ts(v))
	}
	switch f.(type) {
	case z:
		f0 = f.(z)
	case s:
		f0 = z(f.(s))
	case rune:
		f0 = z(s([]rune{f.(rune)}))
	case byte:
		f0 = []byte{f.(byte)}
	default:
		E("type error", ts(f))
	}

	fi := 0
	if len(f0) > 0 {
		for i := 0; i < len(v0); i += 1 {
			switch absI(I(v0[i]) - I(f0[fi])) {
			case 0, 32:
				fi += 1
				if fi == len(f0) {
					cnt += 1
					fi = 0
				}
			default:
				return cnt
			}
		}
	}
	return cnt
}

// ternary
func ty[T any](b bool, t, f T) T {
	if b {
		return t
	} else {
		return f
	}
}

func srp(a any, n int) (o s) {
	return s(repeat(a, n))
}

func repeat(a any, n int) (o []byte) {
	switch a.(type) {
	case byte:
		for i := 0; i < n; i += 1 {
			o = append(o, a.(byte))
		}
	case rune:
		rn := []rune{}
		for i := 0; i < n; i += 1 {
			rn = append(rn, a.(rune))
		}
		o = append(o, []byte(string(rn))...)
	case string:
		for i := 0; i < n; i += 1 {
			o = append(o, []byte(a.(string))...)
		}
	case []byte:
		for i := 0; i < n; i += 1 {
			o = append(o, a.([]byte)...)
		}
	case uint16:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		}
	case uint32:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(uint16)>>24), byte(a.(uint16)>>16), byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		}
	case uint64:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(uint16)>>56), byte(a.(uint16)>>48), byte(a.(uint16)>>40), byte(a.(uint16)>>32), byte(a.(uint16)>>24), byte(a.(uint16)>>16), byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		}
	case int8:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(int8)>>0))
		}
	case int16:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(int16)>>8), byte(a.(int16)>>0))
		}
	case int64:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(int16)>>56), byte(a.(int16)>>48), byte(a.(int16)>>40), byte(a.(int16)>>32), byte(a.(int16)>>24), byte(a.(int16)>>16), byte(a.(int16)>>8), byte(a.(int16)>>0))
		}
	default:
		panic(reflect.TypeOf(a).String())
	}
	return o
}

type Tree struct {
	name     string
	expr     string //表达式,数据,word phrase sentence typed_data;一般只有一个, 多个expr表示多个条件适用于children, 联系描述;
	note     string
	data     any
	children []*Tree //children;
	parent   *Tree
}

// '//'注解只能在行头,以便快速解析;
func TreeFromBytes(r []byte) (t *Tree, err error) {
	t = &Tree{}
	r = bytes.Trim(r, " \t\r\n")
	if len(r) == 0 {
		return NewTree("", "", nil, nil), nil
	}
	lis := ssp(s(r), "\n")
	oldtabcnt := 0
	curt := t
	curtchain := []*Tree{t}
	for i := 0; i < len(lis); i += 1 {
		tabcnt := pc(lis[i], "\t")
		expr := ""
		note := ""
		pq("lis[i]", lis[i])
		if len(lis[i]) >= 2 && lis[i][tabcnt] == '/' && lis[i][tabcnt+1] == '/' {
			note = lis[i]
		} else {
			expr = lis[i]
		}
		//跳过""中string的"//"
		// for j := 0; j < len(lis[i]); j += 1 {
		// 	if lis[i][j] == '"' {
		// 		for ; j < len(lis[i]); j += 1 {
		// 			if lis[i][j] == '\\' {
		// 				if lis[i][j+1] == 'x' {
		// 					j += 2
		// 				} else {
		// 					j += 1
		// 				}
		// 			} else if lis[i][j] == '"' {
		// 				j += 1
		// 				break
		// 			}
		// 		}
		// 	} else if j+1 < len(lis[i]) && lis[i][j] == '/' && lis[i][j+1] == '/' {
		// 		expr = trr(s(lis[i][:j]), " \t\r\n")
		// 		note = s(lis[i][j+2:])
		// 		break
		// 	} else {

		// 	}
		// }
		if expr == "" && note == "" {
			if i+1 == len(lis) {
				pq("continue")
				continue
			}
			expr = lis[i]
		}
		nt := &Tree{expr: expr, note: note}
		if tabcnt == oldtabcnt {
			nt.parent = curt
			curt.children = append(curt.children, nt)
		} else {
			if tabcnt > oldtabcnt {
				if len(curt.children) > 0 {
					curt = curt.children[len(curt.children)-1]
					nt.parent = curt
					curt.children = append(curt.children, nt)
					oldtabcnt = tabcnt
					curtchain = append(curtchain, curt)
				} else {
					oldtabcnt = tabcnt
					nt.parent = curt
					curt.children = append(curt.children, nt)
				}
			} else { //tabcnt < oldtabcnt
				offsetcnt := oldtabcnt - tabcnt
				if offsetcnt >= 1 && offsetcnt <= len(curtchain) {
					curtchain = curtchain[:tabcnt+1]
					curt = curtchain[len(curtchain)-1]
					nt.parent = curt
					curt.children = append(curt.children, nt)
					oldtabcnt = tabcnt
				} else {
					return nil, errors.New("tree document error")
				}
			}
		}
	}
	return t, nil
}

func TreeToBytes(t *Tree) (r []byte) {
	if t == nil {
		return r
	}
	if t.expr == "" && t.note == "" {
		return treeToBytes(t, -1)
	} else {
		return treeToBytes(t, 0)
	}
}

func treeToBytes(t *Tree, deep int) (b []byte) {
	if deep != -1 {
		P(t)
		b = zam(b, repeat('\t', deep), trs(t.expr), ty[s](len(t.note) == 0, "", "\t"), trs(t.note), "\n")
	}
	if len(t.children) == 0 {
		return b
	}
	for _, c := range t.children {
		b = zam(b, treeToBytes(c, deep+1))
	}
	return b
}

type Trees []*Tree

func NewTrees() (o Trees) {
	return Trees([]*Tree{})
}

func (ts Trees) N(na string) (o *Tree) {
	for _, ch := range ts {
		if ch.expr == na {
			return ch
		}
	}
	return o
}

// node by regex
func (ts Trees) R(regex string) (o *Tree) {
	re, ree := regexp.Compile(regex)
	if ree == nil {
		for _, ch := range ts {
			if re.MatchString(ch.expr) {
				return ch
			}
		}
	}
	return o
}

// node parent
func (ts Trees) Parent() (o *Tree) {
	return ts[0].parent
}

// node index
func (ts Trees) I(i int) (o *Tree) {
	return ts[i]
}

// node first
func (ts Trees) First() (o *Tree) {
	return ts[0]
}

// node last
func (ts Trees) Last() (o *Tree) {
	return ts[len(ts)-1]
}

// size
func (ts Trees) Size() int {
	return len(ts)
}

// node root
func (ts Trees) Root() (o *Tree) {
	rt := ts[0].parent
	for rt.parent != nil {
		rt = rt.parent
	}
	return rt
}

// new tree
func NewTree(expr, note string, data any, children []*Tree) (o *Tree) {
	return &Tree{expr: expr, note: note, data: data, parent: nil, children: children}
}

// node expr
func (t *Tree) Expr() (expr string) {
	return t.expr
}

// node note
func (t *Tree) Note() (note string) {
	return t.note
}

// node data
func (t *Tree) Data() (data any) {
	return t.data
}

// node parent
func (t *Tree) Parent() (parent *Tree) {
	pq(t)
	return t.parent
}

// node expr
func (t *Tree) SetExpr(expr string) (o *Tree) {
	t.expr = expr
	return t
}

// node note
func (t *Tree) SetNote(note string) (o *Tree) {
	t.note = note
	return t
}

// node data
func (t *Tree) SetData(data any) (o *Tree) {
	t.data = data
	return t
}

// node set parent
func (t *Tree) SetParent(parent *Tree) (o *Tree) {
	t.parent = parent
	return t
}

// node prepend child
func (t *Tree) ChildFrontAdd(v any) (o *Tree) {
	switch v.(type) {
	case *Tree:
		v.(*Tree).parent = t
		t.children = am[*Tree](t.children, v.(*Tree))
	case []any:
		va := v.([]any)
		if len(va) == 3 && ts(va[0]) == "string" && ts(va[1]) == "string" {
			expr := va[0].(string)
			note := va[1].(string)
			ct := &Tree{expr: expr, note: note, data: va[3], parent: t}
			t.children = am[*Tree]([]*Tree{ct}, t.children)
		} else {
			E("tree children insert parameter error")
		}
	default:
		E("tree children insert parameter error")
	}
	return t
}

// node append child
func (t *Tree) ChildBackAdd(v any) (o *Tree) {
	switch v.(type) {
	case *Tree:
		v.(*Tree).parent = t
		t.children = am[*Tree](t.children, v.(*Tree))
	case []any:
		va := v.([]any)
		if len(va) == 3 && ts(va[0]) == "string" && ts(va[1]) == "string" {
			expr := va[0].(string)
			note := va[1].(string)
			ct := &Tree{expr: expr, note: note, data: va[3], parent: t}
			t.children = am[*Tree](t.children, ct)
		} else {
			E("tree children insert parameter error")
		}
	default:
		E("tree children insert parameter error")
	}
	return t
}

// node children insert
func (t *Tree) ChildrenInsert(i int, v any) (o *Tree) {
	switch v.(type) {
	case *Tree:
		v.(*Tree).parent = t
		t.children = am[*Tree](t.children[:i], v.(*Tree), t.children[i:])
	case []any:
		va := v.([]any)
		if len(va) == 3 && ts(va[0]) == "string" && ts(va[1]) == "string" {
			expr := va[0].(string)
			note := va[1].(string)
			ct := &Tree{expr: expr, note: note, data: va[3], parent: t}
			t.children = am[*Tree](t.children[:i], ct, t.children[i:])
		} else {
			E("tree children insert parameter error")
		}
	default:
		E("tree children insert parameter error")
	}
	return t
}

// node children delete
func (t *Tree) ChildrenFrontDel(i int) (o *Tree) {
	t.children = t.children[1:]
	return t
}

// node children delete
func (t *Tree) ChildrenBackDel(i int) (o *Tree) {
	t.children = t.children[:len(t.children)-1]
	return t
}

// node children delete
func (t *Tree) ChildrenDel(i int) (o *Tree) {
	t.children = am[*Tree](t.children[:i], t.children[i+1:])
	return t
}

// node sibling first
func (t *Tree) SiblingFirst() (o *Tree) {
	return t.parent.children[0]
}

// node sibling last
func (t *Tree) SiblingLast() (o *Tree) {
	return t.parent.children[len(t.parent.children)-1]
}

// node by name
func (t *Tree) SiblingN(na string) (o *Tree) {
	for _, ch := range t.parent.children {
		if ch.expr == na {
			return ch
		}
	}
	return o
}

// node by regex
func (t *Tree) SiblingR(regex string) (o *Tree) {
	re, ree := regexp.Compile(regex)
	if ree == nil {
		for _, ch := range t.parent.children {
			if re.MatchString(ch.expr) {
				return ch
			}
		}
	}
	return o
}

// node index
func (t *Tree) SiblingI(i int) (o *Tree) {
	return t.parent.children[i]
}

// node by name
func (t *Tree) ChildrenN(na string) (o *Tree) {
	for _, ch := range t.children {
		if ch.expr == na {
			return ch
		}
	}
	return o
}

// node by regex
func (t *Tree) ChildrenR(regex string) (o *Tree) {
	re, ree := regexp.Compile(regex)
	if ree == nil {
		for _, ch := range t.children {
			if re.MatchString(ch.expr) {
				return ch
			}
		}
	}
	return o
}

// node index
func (t *Tree) ChildrenI(i int) (o *Tree) {
	return t.children[i]
}

// node children append
func (t *Tree) ChildrenAppend(ch *Tree) (o *Tree) {
	t.children = append(t.children, ch)
	return t
}

// node parent append
func (t *Tree) ParentAppend(ch *Tree) (o *Tree) {
	t.parent.children = append(t.parent.children, ch)
	return t
}

// sibling prev
func (t *Tree) Prev() (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i-1 >= 0 {
				return t.parent.children[i-1]
			}
		}
	}
	return o
}

// sibling next
func (t *Tree) Next() (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i+1 < len(t.parent.children) {
				return t.parent.children[i-1]
			}
		}
	}
	return o
}

// node siblie insert befor
func (t *Tree) SiblingInsertBefor(v *Tree) (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i-1 >= 0 {
				v.parent = t.parent
				t.parent.children = am[*Tree](t.parent.children[:i], v, t.parent.children[i:])
				return v
			}
		}
	}
	return o
}

// node siblie insert after
func (t *Tree) SiblingInsertAfter(v *Tree) (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i-1 >= 0 {
				v.parent = t.parent
				t.parent.children = am[*Tree](t.parent.children[:i+1], v, t.parent.children[i+1:])
				return v
			}
		}
	}
	return o
}

// node sibling insert at
func (t *Tree) SiblingInsert(i int, v *Tree) (o *Tree) {
	v.parent = t.parent
	t.parent.children = am[*Tree](t.parent.children[:i+1], v, t.parent.children[i+1:])
	return v
}

// node sibling length
func (t *Tree) SiblingLength() (i int) {
	return len(t.parent.children)
}

// node move to parent
func (t *Tree) MoveToParent() (o *Tree) {
	t = t.parent
	return t
}

// node children
func (t *Tree) Children() (o Trees) {
	return Trees(t.children)
}

// node set children
func (t *Tree) SetChildren(ts Trees) (o *Tree) {
	t.children = []*Tree(ts)
	return t
}

// node children first
func (t *Tree) ChildrenFirst() (o *Tree) {
	if len(t.children) > 0 {
		return t.children[0]
	}
	return nil
}

// node children last
func (t *Tree) ChildrenLast() (o *Tree) {
	if len(t.children) > 0 {
		return t.children[len(t.children)-1]
	}
	return nil
}

// node parent children
func (t *Tree) ParentChildren() (o Trees) {
	return Trees(t.parent.children)
}

// node root
func (t *Tree) Root() (o *Tree) {
	rt := t
	for rt.parent != nil {
		rt = rt.parent
	}
	return rt
}

// node move to root
func (t *Tree) MoveToRoot() (o *Tree) {
	rt := t
	for rt.parent != nil {
		rt = rt.parent
	}
	t = rt
	return rt
}

// node path
func (t *Tree) Path(sep string) (o string) {
	rt := t
	o += trs(t.expr) + ty[s](len(t.note) == 0, "", "\t") + trs(t.note)
	for rt.parent != nil {
		rt = rt.parent
		o += sep + trs(t.expr) + ty[s](len(t.note) == 0, "", "\t") + trs(t.note)
	}
	return o
}

// node path chain
func (t *Tree) PathNodes() (o []*Tree) {
	rt := t
	o = append(o, rt)
	for rt.parent != nil {
		rt = rt.parent
		o = append(o, rt)
	}
	return o
}

// node path length
func (t *Tree) PathLen() (o int) {
	rt := t
	for rt.parent != nil {
		rt = rt.parent
		o += 1
	}
	return o
}

// node path
func (t *Tree) NodeGet(path, sep string) (o *Tree) {
	pathls := ssp(path, sep)
	var bprefixslash bool
	var curt *Tree
	if spre(path, sep) {
		bprefixslash = true
		curt = t.Root()
	} else {
		curt = t
	}
	cdirls := t.PathNodes()
	if len(cdirls) > 0 {
		cdirls = cdirls[:len(cdirls)-1]
	}
	if spre(path, sep) {
		if len(cdirls) > 0 {
			cdirls = cdirls[:1]
		}
	}
	for i := 0; i < len(pathls); i++ {
		if pathls[i] == "." || pathls[i] == "" {
			if bprefixslash && len(cdirls) == 0 {
				//cdirls = append(cdirls, "")
			}
		} else if pathls[i] == ".." {
			if len(pathls)-1 >= 0 {
				curt = curt.parent
				cdirls = cdirls[:len(cdirls)-1]
			}
		} else {
			pin := curt.ChildrenN(pathls[i])
			cdirls = append(cdirls, pin)
		}
	}
	return cdirls[len(cdirls)-1]
}

// xpath
var _ xpath.NodeNavigator = &TreeNodeNavigator{}

// TreeDisableSelectorCache will disable caching for the query selector if value is true.
var TreeDisableSelectorCache = false

// TreeSelectorCacheMaxEntries allows how many selector object can be caching. Default is 50.
// Will disable caching if TreeSelectorCacheMaxEntries <= 0.
var TreeSelectorCacheMaxEntries = 1000

var (
	TreeCacheOnce  sync.Once
	TreeCache      *lru.Cache
	TreeCacheMutex sync.Mutex
)

func getQuery(expr string) (*xpath.Expr, error) {
	if TreeDisableSelectorCache || TreeSelectorCacheMaxEntries <= 0 {
		return xpath.Compile(expr)
	}
	TreeCacheOnce.Do(func() {
		TreeCache = lru.New(TreeSelectorCacheMaxEntries)
	})
	TreeCacheMutex.Lock()
	defer TreeCacheMutex.Unlock()
	if v, ok := TreeCache.Get(expr); ok {
		return v.(*xpath.Expr), nil
	}
	v, err := xpath.Compile(expr)
	if err != nil {
		return nil, err
	}
	TreeCache.Add(expr, v)
	return v, nil

}

// TreeCreateXPathNavigator creates a new xpath.TreeNodeNavigator for the specified html.Tree.
func TreeCreateXPathNavigator(top *Tree) *TreeNodeNavigator {
	return &TreeNodeNavigator{cur: top, root: top}
}

// Find is like QueryAll but will panics if `expr` cannot be parsed.
func TreeFind(top *Tree, expr string) []*Tree {
	nodes, err := TreeQueryAll(top, expr)
	if err != nil {
		panic(err)
	}
	return nodes
}

// FindOne is like Query but will panics if `expr` cannot be parsed.
func TreeFindOne(top *Tree, expr string) *Tree {
	node, err := TreeQuery(top, expr)
	if err != nil {
		panic(err)
	}
	return node
}

// QueryAll searches the Tree that matches by the specified XPath expr.
// Return an error if the expression `expr` cannot be parsed.
func TreeQueryAll(top *Tree, expr string) ([]*Tree, error) {
	exp, err := getQuery(expr)
	if err != nil {
		return nil, err
	}
	return TreeQuerySelectorAll(top, exp), nil
}

// Query searches the Tree that matches by the specified XPath expr,
// and returns first element of matched.
func TreeQuery(top *Tree, expr string) (*Tree, error) {
	exp, err := getQuery(expr)
	if err != nil {
		return nil, err
	}
	return TreeQuerySelector(top, exp), nil
}

// QuerySelectorAll searches all of the Tree that matches the specified XPath selectors.
func TreeQuerySelectorAll(top *Tree, selector *xpath.Expr) []*Tree {
	t := selector.Select(TreeCreateXPathNavigator(top))
	var elems []*Tree
	for t.MoveNext() {
		elems = append(elems, (t.Current().(*TreeNodeNavigator)).cur)
	}
	return elems
}

// QuerySelector returns the first matched XML Tree by the specified XPath selector.
func TreeQuerySelector(top *Tree, selector *xpath.Expr) *Tree {
	t := selector.Select(TreeCreateXPathNavigator(top))
	if t.MoveNext() {
		return (t.Current().(*TreeNodeNavigator)).cur
	}
	return nil
}

// TreeNodeNavigator is for navigating JSON document.
type TreeNodeNavigator struct {
	root, cur *Tree
	attri     int
}

func (a *TreeNodeNavigator) Current() *Tree {
	return a.cur
}

func (a *TreeNodeNavigator) NodeType() xpath.NodeType {
	if a.cur.parent == nil {
		return xpath.RootNode
	} else if len(a.cur.children) == 0 {
		return xpath.TextNode
	} else {
		return xpath.ElementNode
	}
}

func (a *TreeNodeNavigator) LocalName() string {
	if a.attri != -1 {
		return a.cur.data.([]string)[a.attri*2]
	}
	return ""
}

func (a *TreeNodeNavigator) Prefix() string {
	return ""
}

func (a *TreeNodeNavigator) Value() string {
	if a.attri != -1 {
		return a.cur.data.([]string)[a.attri*2+1]
	}
	return trs(a.cur.expr) + ty[s](len(a.cur.note) == 0, "", "\t") + trs(a.cur.note)
}

func (a *TreeNodeNavigator) GetValue() interface{} {
	return a.cur.expr
}

func (a *TreeNodeNavigator) Copy() xpath.NodeNavigator {
	n := *a
	return &n
}

func (a *TreeNodeNavigator) MoveToRoot() {
	a.cur = a.root
}

func (a *TreeNodeNavigator) MoveToParent() bool {

	if n := a.cur.parent; n != nil {
		a.cur = n
		if a.attri != -1 {
			a.attri = -1
		}
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveToNextAttribute() bool {
	switch a.cur.data.(type) {
	case []string:
		if a.attri+1 < len(a.cur.data.([]string))/2 {
			a.attri += 1
			return true
		}
	}
	return false
}

func (a *TreeNodeNavigator) MoveToChild() bool {
	if a.attri != -1 {
		return false
	}
	if len(a.cur.children) > 0 {
		a.cur = a.cur.children[0]
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveToFirst() bool {
	if a.attri != -1 || a.cur == a.cur.SiblingFirst() {
		return false
	}
	a.cur = a.cur.parent.children[0]
	return true
}

func (a *TreeNodeNavigator) String() string {
	return a.Value()
}

func (a *TreeNodeNavigator) MoveToNext() bool {
	if a.attri != -1 {
		return false
	}
	if n := a.cur.Next(); n != nil {
		a.cur = n
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveToPrevious() bool {
	if a.attri != -1 {
		return false
	}
	if n := a.cur.Prev(); n != nil {
		a.cur = n
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveTo(other xpath.NodeNavigator) bool {
	node, ok := other.(*TreeNodeNavigator)
	if !ok || node.root != a.root {
		return false
	}
	a.cur = node.cur
	a.attri = node.attri
	return true
}

// tree size
func (t *Tree) ChildrenLength() int {
	return len(t.children)
}

// time integer  funcs
func titm(i int64) time.Time {
	return time.Unix(i, 0)
}

func tiMtm(i int64) time.Time {
	return time.Unix(i/1000000, i%1000*1000000)
}

func timtm(i int64) time.Time {
	return time.Unix(i/1000, i%1000*1000)
}

func tintm(i int64) time.Time {
	return time.Unix(i/1000000000, i%1000000000)
}

// time second integer  time string
func tif(i int64) s {
	return time.Unix(i, 0).Format("2006-01-02T15:04:05")
}

// time milli second integer time string
func tifM(i int64) s {
	return time.Unix(i/1000, i%1000*1000000).Format("2006-01-02T15:04:05.999")
}

// time micro second integer time string
func tifm(i int64) s {
	return time.Unix(i/1000000, i%1000000*1000).Format("2006-01-02T15:04:05.999999")
}

// time nano second integer time string
func tifn(i int64) s {
	return time.Unix(0, i).Format("2006-01-02T15:04:05.999999999")
}

// time now  funcs
// time now second fmt string;
func nf() string {
	return time.Now().Format("2006-01-02T15:04:05")
}

// time now nanosecond fmt string;
func nnf() string {
	return time.Now().Format("2006-01-02T15:04:05.999999999")
}

// time now second zone fmt string;
func nfz() string {
	return time.Now().Format(time.RFC3339)
}

// time now nanosecond zone fmt string;
func nfnz() string {
	return time.Now().Format(time.RFC3339Nano)
}

func nsec() int64 {
	return tm().Unix()
}

func nMs() int64 {
	return tm().UnixNano() / 1000000
}

func nms() int64 {
	return tm().UnixNano() / 1000
}

func nna() int64 {
	return tm().UnixNano()
}

// now century
func ncen() int64 {
	return 20
}

// time now second fmt file name string
func nfn() string {
	return tm().Format("20060102T150405")
}

// time now second fmt file name string
func nfnn() string {
	return tm().Format("20060102T150405999999999")
}

func tm() time.Time {
	return time.Now()
}

func now() time.Time {
	return time.Now()
}

// time zero;
func tmzero() time.Time {
	return time.Unix(0, 0)
}

// time max;
func tmmax() time.Time {
	return time.Unix(math.MaxInt64/2, 0)
}

// time second fmt string;
func tmf(t time.Time) string {
	return t.Format("2006-01-02T15:04:05")
}

// time nanosecond fmt string;
func tmnf(t time.Time) string {
	return t.Format("2006-01-02T15:04:05.999999999")
}

// time now second zone fmt string
func tmzf(t time.Time) string {
	return t.Format(time.RFC3339)
}

// time now nano zone fmt string
func tmznf(t time.Time) string {
	return t.Format(time.RFC3339Nano)
}

func tmsec(t time.Time) int64 {
	return t.Unix()
}

func tmMs(t time.Time) int64 {
	return t.UnixNano() / 1000000
}
func tmms(t time.Time) int64 {
	return t.UnixNano() / 1000
}
func tmna(t time.Time) int64 {
	return t.UnixNano()
}

// time now second fmt file name string
func tmfn(t time.Time) string {
	return tm().Format("20060102T150405")
}

// time now second fmt file name string
func tmfnn(t time.Time) string {
	return tm().Format("20060102T150405999999999")
}

// time add +-nanosecod
func tmadd(t1 time.Time, nano int64) time.Time {
	tns := t1.UnixNano() + nano
	return time.Unix(tns/1000000000, tns%1000000000)
}

// time offset
func tmoff(t1, t2 time.Time) int64 {
	return t1.UnixNano() - t2.UnixNano()
}

// string first time;
func sftm(s0 s) time.Time {
	tmre := regexp.MustCompile("\\d{4}[/-\\\\]\\d{2}[/\\\\-]\\d{2}[ T]\\d{2}:\\d{2}(:\\d{2})*")
	s1 := tmre.FindString(s0)
	return stm(s1)
}

// string to time;
func stm(s string) (t time.Time) {
	if si(s, " ") == -1 && si(s, "T") == -1 {
		if len(s) == 5 && si(s, "T") != -1 {
			t0, te := time.Parse("15:04", s)
			if te == nil {
				return t0
			}
		}
		if len(s) == 8 && si(s, " ") != -1 {
			t0, te := time.Parse("15:04:05", s)
			if te == nil {
				return t0
			}
		}
		if si(s, ":") == -1 {
			if si(s, ".") == -1 {
				return time.Date(0, 0, 0, 0, 0, sI(s), 0, nil)
			} else {
				ls := ssp(s, ".")
				for i := len(ls[1]); i < 9; i += 1 {
					ls[1] += "0"
				}
				return time.Date(0, 0, 0, 0, 0, sI(ls[0]), sI(ls[1]), nil)
			}
		} else {
			min := sfs(s, ":")
			s = s[len(min)+1:]
			if si(s, ".") == -1 {
				return time.Date(0, 0, 0, 0, sI(min), sI(s), 0, nil)
			} else {
				ls := ssp(s, ".")
				for i := len(ls[1]); i < 9; i += 1 {
					ls[1] += "0"
				}
				return time.Date(0, 0, 0, 0, sI(min), sI(ls[0]), sI(ls[1]), nil)
			}
		}
	} else if si(s, "/") == -1 {
		if len(s) == 19 && si(s, "T") != -1 {
			t0, te := time.Parse("2006-01-02T15:04:05", s)
			if te == nil {
				return t0
			}
		}
		if len(s) == 19 && si(s, " ") != -1 {
			t0, te := time.Parse("2006-01-02 15:04:05", s)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, "T") != -1 {
			t0, te := time.Parse("2006-01-02T15:04", s)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, " ") != -1 {
			t0, te := time.Parse("2006-01-02 15:04", s)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, "T") != -1 {
			t0, te := time.Parse("2006-01-02", s)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, " ") != -1 {
			t0, te := time.Parse("2006-01-02", s)
			if te == nil {
				return t0
			}
		}
		if si(s, ".") != -1 && si(s, "Z") == -1 {
			if len(s)-si(s, ".") <= 9 {
				for i := len(s) - si(s, "."); i < 9; i += 1 {
					s += "0"
				}
				t0, te := time.Parse("2006-01-02T15:04:05.999999999", s)
				if te == nil {
					return t0
				}
			}
		}
	} else {
		if len(s) == 19 && si(s, "T") != -1 {
			t0, te := time.Parse("2006/01/02T15:04:05", s)
			if te == nil {
				return t0
			}
		}
		if len(s) == 19 && si(s, " ") != -1 {
			t0, te := time.Parse("2006/01/02 15:04:05", s)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, "T") != -1 {
			t0, te := time.Parse("2006/01/02T15:04", s)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, " ") != -1 {
			t0, te := time.Parse("2006/01/02 15:04", s)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, "T") != -1 {
			t0, te := time.Parse("2006/01/02", s)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, " ") != -1 {
			t0, te := time.Parse("2006/01/02", s)
			if te == nil {
				return t0
			}
		}
		if si(s, ".") != -1 && si(s, "Z") == -1 {
			if len(s)-si(s, ".") <= 9 {
				for i := len(s) - si(s, "."); i < 9; i += 1 {
					s += "0"
				}
				t0, te := time.Parse("2006/01/02T15:04:05.999999999", s)
				if te == nil {
					return t0
				}
			}
		}
	}
	t0, te := time.Parse(time.RFC3339, s)
	if te == nil {
		return t0
	}
	t0, te = time.Parse(time.RFC3339Nano, s)
	if te == nil {
		return t0
	}
	ds := regexp.MustCompile("(02) (Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) (2006) (15):(04):(05)").FindAllStringSubmatch(s, 1)
	if len(ds) > 0 {
		return time.Date(sI(ds[0][3]), time.Month(mi(ds[0][2])), sI(ds[0][1]), sI(ds[0][4]), sI(ds[0][5]), sI(ds[0][6]), 0, nil)
	}
	return t
}

// string funcs
func s1clo(s1 []s) (r []s) {
	for _, v := range s1 {
		r = append(r, v)
	}
	return r
}

func si(v, f s) int {
	return strings.Index(v, f)
}

func sli(v, f s) int {
	return strings.LastIndex(v, f)
}

func sia(v, f s) int {
	return strings.IndexAny(v, f)
}

func slia(v, f s) int {
	return strings.LastIndexAny(v, f)
}

func strs(v s) s {
	return strings.Trim(v, " \r\n\t")
}

func str(v, t s) s {
	return strings.Trim(v, t)
}
func strl(v, t s) s {
	return strings.TrimLeft(v, t)
}

func strr(v, t s) s {
	return strings.TrimRight(v, t)
}

// func ssp(v, f s) []s {
// 	return strings.Split(v, f)
// }

// string regex split
func srs(v any, rs s) []s {
	re, e := regexp.Compile(rs)
	if e == nil {
		switch v.(type) {
		case s:
			return re.Split(v.(s), -1)
		case z:
			return re.Split(s(v.(z)), -1)
		default:
			E("type error", ts(v))
		}
	}
	return nil
}

// string regex split n
func srsn(v, rs s, n int) []s {
	re, e := regexp.Compile(rs)
	if e == nil {
		rl := re.Split(v, n)
		return rl
	}
	return nil
}

func srf(v, rs s) []s {
	re, e := regexp.Compile(rs)
	if e == nil {
		return re.FindAllString(v, -1)
	}
	return nil
}

func srr(v, rs, rep s) s {
	re, e := regexp.Compile(rs)
	if e == nil {
		return re.ReplaceAllString(v, rep)
	}
	return ""
}

func srre(v, rs, rep s) s {
	return s(zrre(z(v), rs, rep))
}

func srm(v, rs s) bool {
	re, e := regexp.Compile(rs)
	if e == nil {
		return re.MatchString(v)
	}
	return false
}

// string has prefix
func shp(v, pre s) bool {
	return strings.HasPrefix(v, pre)
}

// string has suffix
func shs(v, pre s) bool {
	return strings.HasSuffix(v, pre)
}

func scnt(v, f s) int {
	return scnt(v, f)
}

func srep(v s, n int) s {
	return s(repeat(v, n))
}

func szti(v s) (t1 time.Time) {
	t, te := time.Parse(v, time.RFC3339)
	if te == nil {
		return t
	}
	return t1
}

func sznti(v s) (t1 time.Time) {
	t, te := time.Parse(v, time.RFC3339Nano)
	if te == nil {
		return t
	}
	return t1
}

func sjoin(v []s, sep s) (r s) {
	return strings.Join(v, sep)
}

func sti(v s) (t1 time.Time) {
	t, te := time.Parse(v, "2006-01-02T15:04:05")
	if te == nil {
		return t
	}
	return t1
}

func snti(v s) (t1 time.Time) {
	t, te := time.Parse(v, "2006-01-02T15:04:05.999999999")
	if te == nil {
		return t
	}
	return t1
}

// func sI(v s) int {
// 	cv,_:=strconv.Atoi(v)
// 	return cv
// }

func sz(v s) z {
	return z(v)
}

func ssor(ss []s) {
	sort.Strings(ss)
}

func zi(v, f z) int {
	return bytes.Index(v, f)
}

func zli(v, f z) int {
	return bytes.LastIndex(v, f)
}

func zia(v z, f s) int {
	return bytes.IndexAny(v, f)
}

func zlia(v z, f s) int {
	return bytes.LastIndexAny(v, f)
}

func ztrs(v z) z {
	return bytes.Trim(v, " \r\n\t")
}

func ztr(v z, t s) z {
	return bytes.Trim(v, t)
}

func ztrl(v z, t s) z {
	return bytes.Trim(v, t)
}

func ztrr(v z, t s) z {
	return bytes.Trim(v, t)
}

//	func zsp(v z, f z) []z {
//		return bytes.Split(v, f)
//	}
func ZSP(s0 z, sep s) []z {
	return bytes.Split(s0, z(sep))
}

func zspn(s0 z, sep s, n int) []z {
	return bytes.SplitN(s0, z(sep), n)
}

func zrs(v z, rs s) []s {
	re, e := regexp.Compile(s(rs))
	if e == nil {
		return re.Split(s(v), -1)
	}
	return nil
}

func zrsn(v z, rs s, n int) []s {
	re, e := regexp.Compile(s(rs))
	if e == nil {
		return re.Split(s(v), n)
	}
	return nil
}

func zrf(v z, rs s) []z {
	re, e := regexp.Compile(s(rs))
	if e == nil {
		return re.FindAll(v, -1)
	}
	return nil
}

func zrr(v z, rs s, rep s) z {
	re, e := regexp.Compile(s(rs))
	if e == nil {
		return re.ReplaceAll(v, z(rep))
	}
	return nil
}

// bytes regex find replace by expression #0 #1...;
func zrre(source []byte, find, repw string) []byte {
	ls := []string{}
	tm := []byte{}
	for ri := 0; ri < len(repw); ri += 1 {
		if ri+3 < len(repw) && repw[ri] == '\\' && repw[ri+1] == 'x' && (repw[ri+2] >= '0' && repw[ri+2] <= '9' || repw[ri+2] >= 'a' && repw[ri+2] <= 'f' || repw[ri+2] >= 'A' && repw[ri+2] <= 'F') && (repw[ri+3] >= '0' && repw[ri+3] <= '9' || repw[ri+3] >= 'a' && repw[ri+3] <= 'f' || repw[ri+3] >= 'A' && repw[ri+3] <= 'F') {
			v64, v64e := strconv.ParseUint(repw[ri+2:ri+2+2], 16, 8)
			if v64e == nil {
				tm = append(tm, byte(v64))
			}
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '\\' && (repw[ri+1] >= '0' && repw[ri+1] <= '9' || repw[ri+1] == '\\' || repw[ri+1] == '#' || repw[ri+1] == '%' || repw[ri+1] == 'n' || repw[ri+1] == 'r' || repw[ri+1] == 't') {
			if repw[ri+1] >= '0' && repw[ri+1] <= '9' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, repw[ri+1:ri+2])
				ri += 1
			} else if repw[ri+1] == 'n' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\n")
				ri += 1
			} else if repw[ri+1] == 'r' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\r")
				ri += 1
			} else if repw[ri+1] == 't' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\t")
				ri += 1
			} else if repw[ri+1] == '\\' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\\")
				ri += 1
			} else if repw[ri+1] == '%' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "%")
				ri += 1
			} else if repw[ri+1] == '#' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "#")
				ri += 1
			} else {
				tm = append(tm, '\\')
			}

		} else if ri+2 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' && repw[ri+1] <= '9' && repw[ri+2] >= '0' && repw[ri+2] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+3]
			ls = append(ls, matag)
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+2]
			ls = append(ls, matag)
			ri += 1
		} else {
			tm = append(tm, repw[ri])
		}
	}
	if len(tm) > 0 {
		ls = append(ls, string(tm))
		tm = tm[:0]
	}
	rls := ls
	re, ree := regexp.Compile(find)
	if ree != nil {
		return source
	}
	gma := re.FindSubmatchIndex(source)
	var newpath []byte
	for _, rl := range rls {
		if len(rl) == 3 && rl[0] == '#' && rl[1] >= '0' && rl[1] <= '9' && rl[2] >= '0' && rl[2] <= '9' {
			maind := sI(rl[1:])
			if 2*maind >= len(gma) {
				newpath = append(newpath, []byte(rl)...)
			} else {
				mastr := source[gma[2*maind]:gma[2*maind+1]]
				newpath = append(newpath, []byte(mastr)...)
			}
		} else if len(rl) == 2 && rl[0] == '#' && rl[1] >= '0' && rl[1] <= '9' {
			maind := sI(rl[1:])
			if 2*maind >= len(gma) {
				newpath = append(newpath, []byte(rl)...)
			} else {
				mastr := source[gma[2*maind]:gma[2*maind+1]]
				newpath = append(newpath, []byte(mastr)...)
			}
		} else {
			newpath = append(newpath, []byte(rl)...)
		}
	}
	if len(newpath) == 0 {
		return source
	} else {
		return newpath
	}
}

func zrm(v z, rs s) bool {
	re, e := regexp.Compile(s(rs))
	if e == nil {
		return re.Match(v)
	}
	return false
}

func zhp(v z, pre s) bool {
	return bytes.HasPrefix(v, z(pre))
}

func zhs(v z, suf s) bool {
	return bytes.HasSuffix(v, z(suf))
}

func zcnt(v, f z) int {
	return cnt(v, f)
}

func zrep(v z, n int) z {
	return repeat(v, n)
}

func zzti(v z) (t1 time.Time) {
	t, te := time.Parse(time.RFC3339, s(v))
	if te == nil {
		return t
	}
	return t1
}

func zznti(v z) (t1 time.Time) {
	t, te := time.Parse(time.RFC3339Nano, s(v))
	if te == nil {
		return t
	}
	return t1
}

func zti(v z) (t1 time.Time) {
	t, te := time.Parse("2006-01-02T15:04:05", s(v))
	if te == nil {
		return t
	}
	return t1
}

func znti(v z) (t1 time.Time) {
	t, te := time.Parse("2006-01-02T15:04:05.999999999", s(v))
	if te == nil {
		return t
	}
	return t1
}

// func zI(v z) int {
// 	iv, _ := strconv.Atoi(s(v))
// 	return iv
// }

func zs(v z) s {
	return s(v)
}

func zsor(ss []z) {
	sor[[]byte](zcmp, ss)
}

func zputle(v z, start, cnt, val int64) (er error) {
	for i := d0; i < cnt; i += 1 {
		v[start+i] = byte(val >> i)
	}
	return er
}

func zputbe(v z, start, cnt, val int64) (er error) {
	for i := d0; i < cnt; i += 1 {
		v[start+i] = byte(val >> (cnt - i - 1))
	}
	return er
}

func zgetle(v z, start, cnt int64) (val int64) {
	for i := d0; i < cnt; i += 1 {
		val |= int64(v[start+i]) << i
	}
	return val
}

func zgetbe(v z, start, cnt int64) (val int64) {
	for i := d0; i < cnt; i += 1 {
		val |= int64(v[start+i]) << (cnt - i - 1)
	}
	return val
}

func zbiput(b z, start, end, val int64) error {
	n := start / 8
	if start%8 != 0 {
		scnt := 8 - start%8
		if end-start < scnt {
			scnt = end - start
		}
		if end-start <= 8 && end < start+(8-start%8) {
			b[n] = bms(b[n], int(start%8), int(end%8-start%8), byte(val))
			return nil
		}
		b[n] = brs(b[n], int(scnt), byte(val>>(end-start-scnt)))
		n2 := (end - start - (8 - start%8)) / 8
		for i := d0; i < n2; i += 1 {
			b[n+i+1] = byte(val >> ((end - start) - (scnt + i*8) - 8))
		}
		if (end-start-scnt)%8 != 0 {
			m := n + n2 + 1
			if ((end-start)-(8-start%8))%8 >= 0 {
				b[m] = bls(b[m], int(end-start-scnt)%8, byte(val))
			}
		}
		return nil
	} else {
		n2 := (end - start) / 8
		for i := d0; i < n2; i += 1 {
			b[n+i] = byte(val >> ((end - start) - i*8 - 8))
		}
		if end%8 != 0 {
			m := n + n2
			mv := 8 - start%8
			if mv == 8 {
				mv = 0
			}
			b[m] = bls(b[m], int((end-start)-mv)%8, byte(val))
		}
		return nil
	}
}

func zbiget(b z, start, end int64) (val int64) {
	if len(b) == 0 {
		return 0
	}
	n := start / 8
	if start%8 == 0 {
		n2 := (end - start) / 8
		for i := int64(0); i < n2; i += 1 {
			val = val<<8 | int64(b[n+i])
		}
		if end%8 != 0 {
			val = val<<((end-start)%8) | int64(b[n+n2]>>(int(end-start)%8))
		}
		return val
	} else {
		lsiz := 8 - start%8
		if end-start < lsiz {
			lsiz = end - start
			return d(b[n]<<start%8) >> (8 - (start%8 + lsiz))
		} else {
			val = int64((b[n] << (8 - lsiz)) >> lsiz)
		}
		n2 := ((end - start) - lsiz) / 8
		for i := int64(0); i < n2; i += 1 {
			val = val<<8 | int64(b[n+i+1])
		}
		if end%8 != 0 {
			if ((end-start)-lsiz)%8 >= 0 {
				val = val<<(((end-start)-lsiz)%8) | int64(b[n+n2+1]>>(int((end-start)-lsiz)%8))
			}
		}
		return val
	}
}

// bit get right start
func bigetrs[T Integer](val, start, totalbit T) T {
	return (val << (T(reflect.TypeOf(val).Bits()) - (totalbit + start))) >> start
}

// biget right start put
func biputrs[T Integer](val, start, totalbit, sv T) T {
	o1 := T((1 << start) - 1)
	o2 := T(1<<(T(reflect.TypeOf(val).Bits())-(start+totalbit))-1) << (start + totalbit)
	o3 := T((1<<totalbit)-1) << start
	val = val | o3
	sv = sv << start
	sv = sv | o1 | o2
	return val & sv
}

// bit get left start
func bigetls[T Integer](val, start, totalbit T) T {
	return ((val << start) >> (T(reflect.TypeOf(val).Bits()) - (totalbit + start)))
}

// bytes cloe
func zclo(a z) z {
	v := make(z, len(a))
	copy(v, a)
	return v
}

// bytes cap all clone
func zacl(a z) z {
	v := make(z, cap(a))
	copy(v[:cap(v)], a[:cap(a)])
	return v[:len(a)]
}

// bit get left start
func biputls[T Integer](val, start, totalbit, sv T) T {
	lb := T((1<<start)-1) << (T(reflect.TypeOf(val).Bits()) - start)
	rb := T(1<<(T(reflect.TypeOf(val).Bits())-(start+totalbit)) - 1)
	mb := T((1<<totalbit)-1) << (T(reflect.TypeOf(val).Bits()) - (start + totalbit))
	val = val | mb
	sv = sv << (T(reflect.TypeOf(val).Bits()) - (start + totalbit))
	sv = sv | lb | rb
	return val & sv
}

// func fs(v float64) (r string) {
// 	retur Fs()
// }

func fsor(ff []float64) {
	sort.Float64s(ff)
}

// func Iz(i int) z {
// 	return z(strconv.Itoa(i))
// }

// func Is(i int) s {
// 	return strconv.Itoa(i)
// }

func Isor(v []int) {
	sort.Ints(v)
}

// char is punct
func cip(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", ts(v))
	}
	if c > 32 && c < 127 && !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
		return true
	}
	return false
}

// char is alpha
func cia(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", ts(v))
	}
	if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' {
		return true
	}
	return false
}

// char is upper
func ciu(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", ts(v))
	}
	if c >= 'A' && c <= 'Z' {
		return true
	}
	return false
}

// char is lower
func cil(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", ts(v))
	}
	if c >= 'a' && c <= 'z' {
		return true
	}
	return false
}

// char is digit
func cid(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", ts(v))
	}
	if c >= '0' && c <= '9' {
		return true
	}
	return false
}

// char is chinese char
func cicn(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", ts(v))
	}
	if cncm == nil {
		loadcncm()
	}
	return cncm[c]
}

// char is space
func cis(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", ts(v))
	}
	if c == ' ' || c == '\r' || c == '\n' {
		return true
	}
	return false
}

func loadcncm() {
	cncres := []rune(cnchars)
	for i := 0; i < len(cncres); i += 1 {
		cncm[cncres[i]] = true
	}
}

// char lower
func clw(c rune) rune {
	if ciu(c) {
		return c + 32
	}
	return c
}

// char upper
func cup(c rune) rune {
	if cil(c) {
		return c - 32
	}
	return c
}

// string print
func sp(f s, vals ...any) s {
	return fmt.Sprintf(f, vals...)
}

func shex(a s) s {
	v := z{}
	sz := z(a)
	for i := 0; i < len(sz); i += 1 {
		v = append(v, z(sp("%02X", sz[i]))...)
	}
	return s(v)
}

func zhex(sz z) s {
	v := z{}
	for i := 0; i < len(sz); i += 1 {
		v = append(v, z(sp("%02X", sz[i]))...)
	}
	return s(v)
}

func fhex(fv f) s {
	a8 := math.Float64bits(fv)
	sz := make(z, 8)
	binary.BigEndian.PutUint64(sz, u(a8))
	v := z{}
	for i := 0; i < len(sz); i += 1 {
		v = append(v, z(sp("%02X", sz[i]))...)
	}
	return s(v)
}

func Ihex(iv int) s {
	sz := make(z, 8)
	binary.BigEndian.PutUint64(sz, u(iv))
	v := z{}
	for i := 0; i < len(sz); i += 1 {
		v = append(v, z(sp("%02X", sz[i]))...)
	}
	return s(v)
}

// file name
func fnti() string {
	return time.Now().Format("20060102T150405")
}

func fntif(t time.Time) string {
	return t.Format("20060102T150405")
}

func fnstd(namedata string) string {
	for i := len(namedata) - 1; i >= 0; i-- {
		if namedata[i] >= 0 && namedata[i] < 32 || namedata[i] == '<' || namedata[i] == '>' || namedata[i] == '|' || namedata[i] == '/' || namedata[i] == '\\' || namedata[i] == ':' || namedata[i] == '?' || namedata[i] == '"' || namedata[i] == '*' || namedata[i] == '%' {
			namedata = namedata[:i] + "%" + fmt.Sprintf("%02x", namedata[i]) + namedata[i+1:]
		}
	}
	if len(namedata) > 0 && namedata[0] == '.' {
		namedata = "%" + fmt.Sprintf("%02x", namedata[0]) + namedata[1:]
	}
	if len(namedata) > 0 && namedata[len(namedata)-1] == '.' {
		namedata = namedata[:len(namedata)-1] + "%" + fmt.Sprintf("%02x", namedata[0])
	}
	namedata = strings.Trim(namedata, " \r\n\t")
	namedata = regexp.MustCompile("[ \r\n\t]*/[ \r\n\t]*").ReplaceAllString(namedata, "/")
	return namedata
}

// file naame enode
func fnen(namedata string) string {
	for i := len(namedata) - 1; i >= 0; i-- {
		if namedata[i] >= 0 && namedata[i] < 32 || namedata[i] >= 128 || namedata[i] == '/' || namedata[i] == '\\' || namedata[i] == ':' || namedata[i] == '?' || namedata[i] == '"' || namedata[i] == '%' || namedata[i] == '&' || namedata[i] == '=' || namedata[i] == '$' || namedata[i] == '#' || namedata[i] == '^' || namedata[i] == '{' || namedata[i] == '}' || namedata[i] == ',' || namedata[i] == ';' || namedata[i] == '+' || namedata[i] == '*' || namedata[i] == '<' || namedata[i] == '>' || namedata[i] == '|' {
			namedata = namedata[:i] + "%" + fmt.Sprintf("%02x", namedata[i]) + namedata[i+1:]
		}
	}
	return namedata
}

// file naame decode
func fnde(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '%' && i+3 <= len(name) && (name[i+1] >= '0' && name[i+1] <= '9' || name[i+1] >= 'a' && name[i+1] <= 'f' || name[i+1] >= 'A' && name[i+1] <= 'F') && (name[i+2] >= '0' && name[i+2] <= '9' || name[i+2] >= 'a' && name[i+2] <= 'f' || name[i+2] >= 'A' && name[i+2] <= 'F') {
			val, vale := strconv.ParseInt(name[i : i+3][1:], 16, 32)
			if vale == nil {
				name = name[:i] + string([]byte{byte(val)}) + name[i+3:]
			}
		}
	}
	return name
}

// base64
func b64en(v z) (r s) {
	return base64.StdEncoding.EncodeToString(v)
}

func b64de(v s) (r z) {
	r, _ = base64.StdEncoding.DecodeString(v)
	return r
}

// go routine id
func goid() int {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	idField := strings.Fields(strings.TrimPrefix(string(buf[:n]), "goroutine "))[0]
	id, err := strconv.Atoi(idField)
	if err != nil {
		E(fmt.Sprintf("cannot get goroutine id: %v", err))
	}
	return id
}

// sort and intersect
func sits[T any](cmpf func(a, b T) int, valss ...[]T) (c []T) {
	sortedvss := [][]T{}
	for _, a := range valss {
		a1 := sor[T](cmpf, a)
		sortedvss = append(sortedvss, a1)
	}
	return its[T](cmpf, sortedvss...)
}

// direct intersect
func its[T any](cmpf func(a, b T) int, sortedvss ...[]T) (c []T) {
	aslen := make([]int, len(sortedvss))
	aseof := func(asle []int) bool {
		for n, i := range asle {
			if i >= len(sortedvss[n]) {
				return true
			}
		}
		return false
	}
	tf := make([]T, len(sortedvss))
	for true {
		if aseof(aslen) {
			break
		}
		tf = tf[:0]
		for n, _ := range sortedvss {
			tf = append(tf, sortedvss[n][aslen[n]])
		}
		tf = sor[T](cmpf, tf)
		if len(tf)-1 < 0 {
			return nil
		}
		mv := tf[len(tf)-1]
		bs := true
		for i := 0; i < len(tf); i += 1 {
			if cmpf(tf[i], mv) != 0 {
				bs = false
				break
			}
		}
		if bs {
			for n, _ := range aslen {
				aslen[n] += 1
			}
			c = append(c, mv)
		} else {
			for n, _ := range sortedvss {
				for aslen[n] < len(sortedvss[n]) && cmpf(sortedvss[n][aslen[n]], mv) < 0 {
					aslen[n] += 1
				}
			}
		}
	}
	return c
}

func znsor(v z, n int) z {
	left := 0
	right := len(v)/n - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p*n : p*n+n]
	i, j := left, right
	for i <= j {
		for j >= p && bytes.Compare(v[j*n:j*n+n], temp) >= 0 {
			j--
		}
		if j > p {
			copy(v[p*n:p*n+n], v[j*n:j*n+n])
			p = j
		}
		for i <= p && bytes.Compare(v[i*n:i*n+n], temp) <= 0 {
			i++
		}
		if i < p {
			copy(v[p*n:p*n+n], v[i*n:i*+n])
			p = i
		}
	}
	copy(v[p*n:p*n+n], temp)
	if p-left > 1 {
		znsor(v[left*n:p*n], n)
	}
	if right-p > 1 {
		znsor(v[p*n+n:right*n+n], n)
	}
	return v
}

// sort [][]bytes
func zzsor(v []z) []z {
	left := 0
	right := len(v) - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && zcmp(v[j], temp) >= 0 {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && zcmp(v[i], temp) <= 0 {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		zzsor(v[left:p])
	}
	if right-p > 1 {
		zzsor(v[p+1 : right+1])
	}
	return v
}

// bytes integer usorted intersect
func zits(n int, valss ...[]byte) (c []byte) {
	sortedvss := [][]byte{}
	for _, a := range valss {
		a1 := znsor(a, n)
		sortedvss = append(sortedvss, a1)
	}
	return zsits(n, sortedvss...)
}

// bytes integer sorted intersect
func zsits(n int, sortedvss ...[]byte) (c []byte) {
	aslen := make([]int, len(sortedvss))
	aseof := func(asle []int) bool {
		for n, i := range asle {
			if i >= len(sortedvss[n]) {
				return true
			}
		}
		return false
	}
	tf := make([][]byte, len(sortedvss))
	for true {
		if aseof(aslen) {
			break
		}
		tf = tf[:0]
		for m, _ := range sortedvss {
			tf = append(tf, sortedvss[m][aslen[m]*n:aslen[m]*n+n])
		}
		tf = zzsor(tf)
		if len(tf)-1 < 0 {
			return nil
		}
		mv := tf[len(tf)-1]
		bs := true
		for i := 0; i < len(tf); i += 1 {
			if zcmp(tf[i], mv) != 0 {
				bs = false
				break
			}
		}
		if bs {
			for m, _ := range aslen {
				aslen[m] += 1
			}
			c = append(c, mv...)
		} else {
			for m, _ := range sortedvss {
				for aslen[m] < len(sortedvss[m]) && zcmp(sortedvss[m][aslen[m]*n:aslen[m]*n+n], mv) < 0 {
					aslen[m] += 1
				}
			}
		}
	}
	return c
}

// file funcs
// file mod time
func fimt(f s) (modtm time.Time) {
	st, ste := os.Stat(f)
	if ste == nil {
		return st.ModTime()
	}
	return modtm
}

// files max mod time
func fimtmax(fa ...s) (mt time.Time) {
	for _, f := range fa {
		fmt := fimt(f)
		if mt.Before(fmt) {
			mt = fmt
		}
	}
	return mt
}

// name encode
func finaenc(name string) string {
	var newnbs z
	i := 0
	if len(name) > 0 && name[len(name)-1] == '.' {
		name = name[:len(name)-1] + fmt.Sprintf("%%%02x", '.')
	}
	for ; i < len(name); i += 1 {
		if name[i] >= 0 && name[i] < 32 || name[i] == 127 || name[i] == '\\' || name[i] == '/' || name[i] == '|' || name[i] == ':' || name[i] == '*' || name[i] == '?' || name[i] == '<' || name[i] == '>' {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		} else if name[i] == '%' {
			newnbs = append(newnbs, []byte("%%")...)
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	if len(name) > 0 && name[0] == ' ' {
		newnbs = append([]byte("%20"), newnbs[1:]...)
	}
	if len(name)-1 >= 0 && name[len(name)-1] == ' ' {
		newnbs = append(newnbs[:len(newnbs)-1], []byte("%20")...)
	}
	rightdotcnt := 0
	for i := len(newnbs) - 1; i >= 0; i-- {
		if newnbs[i] == '.' {
			rightdotcnt += 1
		} else {
			break
		}
	}
	if rightdotcnt > 0 {
		newnbs = newnbs[:len(newnbs)-rightdotcnt]
		for i := 0; i < rightdotcnt; i++ {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		}
	}
	str := string(newnbs)
	return str
}

// name decode
func finadec(name string) string {
	newnbs := []byte{}
	for i := 0; i < len(name); i += 1 {
		if name[i] == '%' {
			if i+1 < len(name) && name[i+1] == '%' {
				newnbs = append(newnbs, '%')
				i += 1
			} else if i+3 <= len(name) {
				hex := name[i+1 : i+3]
				val, vale := strconv.ParseInt(hex, 16, 32)
				if vale == nil {
					newnbs = append(newnbs, byte(val))
					i += 2
				} else {
					newnbs = append(newnbs, '%')
				}
			} else {
				newnbs = append(newnbs, '%')
			}
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	return string(newnbs)
}

// file name standard
func finastd(nameraw string) string {
	for i := len(nameraw) - 1; i >= 0; i-- {
		if nameraw[i] >= 0 && nameraw[i] < 32 || nameraw[i] == '<' || nameraw[i] == '>' || nameraw[i] == '|' || nameraw[i] == '/' || nameraw[i] == '\\' || nameraw[i] == ':' || nameraw[i] == '?' || nameraw[i] == '"' || nameraw[i] == '*' || nameraw[i] == '%' {
			nameraw = nameraw[:i] + "%" + fmt.Sprintf("%02x", nameraw[i]) + nameraw[i+1:]
		}
	}
	if len(nameraw) > 0 && nameraw[0] == '.' {
		nameraw = "%" + fmt.Sprintf("%02x", nameraw[0]) + nameraw[1:]
	}
	if len(nameraw) > 0 && nameraw[len(nameraw)-1] == '.' {
		nameraw = nameraw[:len(nameraw)-1] + "%" + fmt.Sprintf("%02x", nameraw[0])
	}
	nameraw = strings.Trim(nameraw, " \r\n\t")
	nameraw = regexp.MustCompile("[ \r\n\t]*/[ \r\n\t]*").ReplaceAllString(nameraw, "/")
	return nameraw
}

// file exist;
func fie(path string) bool {
	fi, err := os.Stat(path)
	if err == nil {
		if fi.IsDir() {
			return false
		} else {
			return true
		}
	} else {
		return false
	}
}

// file read all
func fir(pa s) z {
	ctt, _ := ioutil.ReadFile(pa)
	return ctt
}

// file read at position
func firp(pa s, pos int64, rdb z) (er error) {
	fh, fie := fioe(pa)
	if fh != nil {
		_, er := fh.ReadAt(rdb, pos)
		if er != nil {
			fh.Close()
			return er
		}
		return fh.Close()
	}
	return fie
}

// file read last
func firl(pa s, rdb z) (er error) {
	fh, fie := fioe(pa)
	if fh != nil {
		st, ste := fh.Stat()
		if ste == nil {
			pos := st.Size() - d(len(rdb))
			fh.Seek(pos, os.SEEK_SET)
			_, er := fh.ReadAt(rdb, pos)
			if er != nil {
				fh.Close()
				return er
			}
			return fh.Close()
		} else {
			fh.Close()
			return ste
		}
	}
	return fie
}

// file write bytes or string all
func fiw(pa s, w any) error {
	dir := padi(paa(pa))
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	switch w.(type) {
	case string:
		return ioutil.WriteFile(pa, z(w.(s)), 0666)
	case []string:
		return ioutil.WriteFile(pa, z(sjoin(w.([]s), "\n")), 0666)
	case []byte:
		return ioutil.WriteFile(pa, w.(z), 0666)
	case byte:
		return ioutil.WriteFile(pa, []byte{w.(byte)}, 0666)
	case rune:
		rn := s([]rune{w.(rune)})
		return ioutil.WriteFile(pa, z(rn), 0666)
	case []rune:
		rn := s(w.([]rune))
		return ioutil.WriteFile(pa, z(rn), 0666)
	case int8:
		return ioutil.WriteFile(pa, []byte{byte(w.(int8))}, 0666)
	case int16:
		v := []byte{byte(w.(int16) >> 8), byte(w.(int16) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case int64:
		v := []byte{byte(w.(int16) >> 56), byte(w.(int16) >> 48), byte(w.(int16) >> 40), byte(w.(int16) >> 32), byte(w.(int16) >> 24), byte(w.(int16) >> 16), byte(w.(int16) >> 8), byte(w.(int16) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case uint16:
		v := []byte{byte(w.(uint16) >> 8), byte(w.(uint16) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case uint32:
		v := []byte{byte(w.(uint32) >> 24), byte(w.(uint32) >> 16), byte(w.(uint32) >> 8), byte(w.(uint32) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case uint64:
		v := []byte{byte(w.(uint64) >> 56), byte(w.(uint64) >> 48), byte(w.(uint64) >> 40), byte(w.(uint64) >> 32), byte(w.(uint64) >> 24), byte(w.(uint64) >> 16), byte(w.(uint64) >> 8), byte(w.(uint64) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case bool:
		if w.(bool) {
			return ioutil.WriteFile(pa, []byte{1}, 0666)
		} else {
			return ioutil.WriteFile(pa, []byte{0}, 0666)
		}
	case float32:
		u4 := math.Float32bits(w.(float32))
		v := []byte{byte(u4 >> 24), byte(u4 >> 16), byte(u4 >> 8), byte(u4 >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case float64:
		u8 := math.Float64bits(w.(float64))
		v := []byte{byte(u8 >> 56), byte(u8 >> 48), byte(u8 >> 40), byte(u8 >> 32), byte(u8 >> 24), byte(u8 >> 16), byte(u8 >> 8), byte(u8 >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	default:
		E("type error", ts(w))
	}
	return errors.New("save fail.")
}

// file write at position
func fiwp(pa s, pos int64, rdb z) (er error) {
	fh, fie := fioe(pa)
	if fh != nil {
		_, er := fh.WriteAt(rdb, pos)
		if er != nil {
			fh.Close()
			return er
		}
		return fh.Close()
	}
	return fie
}

// file read all
func firmap[A Sortable, B any](pa s) (m map[A]B) {
	m = make(map[A]B, 0)
	ctt, _ := ioutil.ReadFile(pa)
	ctt = deflate(ctt, nil)
	var av A
	var bv B
	var a, b any = av, bv
	for i := 0; i < len(ctt); {
		var ky A
		v := reflect.ValueOf(&ky).Elem()
		switch a.(type) {
		case byte:
			v.SetUint(u(ctt[i]))
			i += 1
		case uint16:
			v.SetUint(u(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case uint32:
			v.SetUint(u(binary.BigEndian.Uint32(ctt[i : i+4])))
			i += 4
		case uint64:
			v.SetUint(u(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int8:
			v.SetInt(d(ctt[i]))
			i += 1
		case int16:
			v.SetInt(d(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case int32:
			v.SetInt(d(binary.BigEndian.Uint32(ctt[i : i+2])))
			i += 4
		case int64:
			v.SetInt(d(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int:
			v.SetInt(d(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case uint:
			v.SetUint(u(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case float64:
			v.SetFloat(f(math.Float64frombits(binary.BigEndian.Uint64(ctt[i : i+8]))))
			i += 8
		case float32:
			v.SetFloat(f(math.Float32frombits(binary.BigEndian.Uint32(ctt[i : i+4]))))
			i += 8
		case bool:
			if ctt[i] == 0 {
				v.SetBool(false)
			} else {
				v.SetBool(true)
			}
			i += 1
		case s:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			v.SetString(s(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		case z:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			v.SetBytes(clo(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		default:
			E("type error", ts(a))
		}

		var ve B
		vv := reflect.ValueOf(&ve).Elem()
		i += 1 + I(ctt[0])
		switch b.(type) {
		case byte:
			vv.SetUint(u(ctt[i]))
			i += 1
		case uint16:
			vv.SetUint(u(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case uint32:
			vv.SetUint(u(binary.BigEndian.Uint32(ctt[i : i+4])))
			i += 4
		case uint64:
			vv.SetUint(u(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int8:
			vv.SetInt(d(ctt[i]))
			i += 1
		case int16:
			vv.SetInt(d(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case int32:
			vv.SetInt(d(binary.BigEndian.Uint32(ctt[i : i+2])))
			i += 4
		case int64:
			vv.SetInt(d(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int:
			vv.SetInt(d(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case uint:
			vv.SetUint(u(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case float64:
			vv.SetFloat(f(math.Float64frombits(binary.BigEndian.Uint64(ctt[i : i+8]))))
			i += 8
		case float32:
			vv.SetFloat(f(math.Float32frombits(binary.BigEndian.Uint32(ctt[i : i+4]))))
			i += 8
		case bool:
			if ctt[i] == 0 {
				vv.SetBool(false)
			} else {
				vv.SetBool(true)
			}
			i += 1
		case s:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			vv.SetString(s(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		case z:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			vv.SetBytes(clo(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		default:
			E("type error", ts(b))
		}
		m[ky] = ve
	}
	return m
}

// file write all
func fiwmap[A Sortable, B any](pa s, m map[A]B) error {
	dir := padi(paa(pa))
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}

	w := z{}
	buf := make(z, 0)
	for k, v := range m {
		var ka, va any = k, v
		kvz := z{}
		switch ka.(type) {
		case byte:
			kvz = append(kvz, ka.(byte))
		case uint16:
			kvz = append(kvz, u2z(ka.(u2), buf)...)
		case uint32:
			kvz = append(kvz, u4z(ka.(u4), buf)...)
		case uint64:
			kvz = append(kvz, uz(ka.(u), buf)...)
		case int8:
			kvz = append(kvz, byte(ka.(int8)))
		case int16:
			kvz = append(kvz, d2z(ka.(d2), buf)...)
		case int32:
			kvz = append(kvz, d4z(ka.(d4), buf)...)
		case int64:
			kvz = append(kvz, dz(ka.(d), buf)...)
		case int:
			kvz = append(kvz, Iz(ka.(I), buf)...)
		case uint:
			kvz = append(kvz, Uz(ka.(U), buf)...)
		case float64:
			kvz = append(kvz, fz(ka.(float64), buf)...)
		case float32:
			kvz = append(kvz, f4z(ka.(float32), buf)...)
		case bool:
			if ka.(bool) {
				kvz = append(kvz, 1)
			} else {
				kvz = append(kvz, 0)
			}
		case s:
			kvz = append(kvz, u4z(lu4(ka.(s)), buf)...)
			kvz = append(kvz, z(ka.(s))...)
		case z:
			kvz = append(kvz, u4z(lu4(ka.(z)), buf)...)
			kvz = append(kvz, z(ka.(z))...)
		default:
			E("type error", ts(ka))
		}

		switch va.(type) {
		case byte:
			kvz = append(kvz, va.(byte))
		case uint16:
			kvz = append(kvz, u2z(va.(u2), buf)...)
		case uint32:
			kvz = append(kvz, u4z(va.(u4), buf)...)
		case uint64:
			kvz = append(kvz, uz(va.(u), buf)...)
		case int8:
			kvz = append(kvz, byte(va.(int8)))
		case int16:
			kvz = append(kvz, d2z(va.(d2), buf)...)
		case int32:
			kvz = append(kvz, d4z(va.(d4), buf)...)
		case int64:
			kvz = append(kvz, dz(va.(d), buf)...)
		case int:
			kvz = append(kvz, Iz(va.(I), buf)...)
		case uint:
			kvz = append(kvz, Uz(va.(U), buf)...)
		case float64:
			kvz = append(kvz, fz(va.(float64), buf)...)
		case float32:
			kvz = append(kvz, f4z(va.(float32), buf)...)
		case bool:
			if va.(bool) {
				kvz = append(kvz, 1)
			} else {
				kvz = append(kvz, 0)
			}
		case s:
			kvz = append(kvz, u4z(lu4(va.(s)), buf)...)
			kvz = append(kvz, z(va.(s))...)
		case z:
			kvz = append(kvz, u4z(lu4(va.(z)), buf)...)
			kvz = append(kvz, z(va.(z))...)
		default:
			E("type error", ts(va))
		}
		w = append(w, kvz...)
	}
	return ioutil.WriteFile(pa, enflate(w, 7, nil), 0666)
}

// file append
func fia(pa s, w z) (er error) {
	dir := padi(paa(pa))
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}

	ff, ffe := os.OpenFile(pa, os.O_RDWR|os.O_CREATE, 0666)
	if ffe == nil {
		ff.Seek(0, os.SEEK_END)
		_, er = ff.Write(w)
		er = ff.Close()
		return er
	} else {
		return ffe
	}
}

// file millisecond time
func fisec(pa string) int64 {
	st, ste := os.Stat(pa)
	if ste == nil {
		return st.ModTime().Unix()
	}
	return 0
}

// file millisecond time
func fims(pa string) int64 {
	st, ste := os.Stat(pa)
	if ste == nil {
		return st.ModTime().UnixMilli()
	}
	return 0
}

// file path lastname previous dot add
func fida(pa, add s) s {
	p1 := sla(pa, "/\\")
	p2 := sla(pa, ".")
	if p2 > p1 {
		return pa[:p2] + add + pa[p2:]
	}
	return pa + add
}

// file open with error
func fioe(path string) (of *os.File, er error) {
	dir := padi(paa(path))
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}

	var ofe error
	of, ofe = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if ofe != nil {
		return nil, ofe
	}
	return of, nil
}

// file open with truncate to 0 with error
func fiote(path string) (of *os.File, er error) {
	dir := padi(paa(path))
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	var ofe error
	of, ofe = os.OpenFile(path, os.O_TRUNC|os.O_CREATE|os.O_RDWR, 0666)
	if ofe != nil {
		return nil, ofe
	}
	return of, nil
}

// file funcs
func fist(fpa s) fs.FileInfo {
	st, ste := os.Stat(fpa)
	if ste == nil {
		return st
	}
	return nil
}

// file open with create append;
func fio(path string) (of *os.File) {
	dir := padi(paa(path))
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	var ofe error
	of, ofe = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if ofe != nil {
		P(ofe)
	}
	return of
}

// file read at;
func fira(of *os.File, pos, rdn int64) (da []byte) {
	bf := make([]byte, rdn)
	rn, rde := of.ReadAt(bf, pos)
	if rde == nil {
		return bf[:rn]
	}
	return nil
}

// file write at:
func fiwa(of *os.File, pos int64, da []byte) (er error) {
	_, er = of.WriteAt(da, pos)
	return er
}

// file truncate to size
func fitrunc(of *os.File, newsize int64) (er error) {
	er = of.Truncate(newsize)
	return er
}

// file size
func fisi(of *os.File) (size int64) {
	ed, ede := of.Seek(0, os.SEEK_END)
	if ede == nil {
		return ed
	} else {
		return -1
	}
}

// file size
func fisize(fpa s) (size int64) {
	st, ste := os.Stat(fpa)
	if ste == nil {
		return st.Size()
	} else {
		return 0
	}
}

// file close
func ficl(of *os.File) (er error) {
	er = of.Close()
	return er
}

// file open with truncate to 0;
func fiot(path string) (of *os.File) {
	dir := padi(paa(path))
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	var ofe error
	of, ofe = os.OpenFile(path, os.O_TRUNC|os.O_CREATE|os.O_RDWR, 0666)
	if ofe != nil {
		P(ofe)
	}
	return of
}

func dimk(dipath string) error {
	return os.MkdirAll(dipath, 0666)
}

// dir funcs
// dir regex get file max mod time
func dimt(root, dir string, sre *regexp.Regexp) (mt time.Time) {
	if dir == "" {
		return mt
	}
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				dtr := dimt(root, dir+ent.Name(), sre)
				if dtr.After(mt) {
					mt = dtr
				}
			} else {
				fpa := dir + ent.Name()
				if sre.MatchString(fpa[len(root):]) {
					fmt := fimt(dir + ent.Name())
					if fmt.After(mt) {
						mt = fmt
					}
				}
			}
		}
	}
	return mt
}

// dir get after time files;
func diaf(dir string, aftti time.Time, sre *regexp.Regexp, allfile *[]string) error {
	if dir == "" {
		return nil
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				diaf(dir+ent.Name(), aftti, sre, allfile)
			} else {
				fpa := dir + ent.Name()
				if sre.MatchString(fpa) {
					fmt := fimt(fpa)
					if aftti.Before(fmt) {
						*allfile = append(*allfile, dir+ent.Name())
					}
				}
			}
		}
	}
	return ene
}

// dir regex get files
func dirgf(root, dir string, sre *regexp.Regexp, allfile *[]string) error {
	if dir == "" {
		return nil
	}
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				dirgf(root, dir+ent.Name(), sre, allfile)
			} else {
				fpa := dir + ent.Name()
				if sre.MatchString(fpa[len(root):]) {
					*allfile = append(*allfile, dir+ent.Name())
				}
			}
		}
	}
	return ene
}

// dir star match get all file;
func dism(root, dir string, searchword s, allfile *[]string) error {
	if dir == "" {
		return nil
	}
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				dism(root, dir+ent.Name(), searchword, allfile)
			} else {
				fpa := dir + ent.Name()
				if sm(searchword, fpa[len(root):]) {
					*allfile = append(*allfile, dir+ent.Name())
				}
			}
		}
	}
	return ene
}

// dir regex get all filepaths aand size and modtime;
func dirga(root, dir s, regex *regexp.Regexp, filepaths *[]string, fsizes, fmodsecs *[]int64) error {
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || 0x8000000 == ent.Type() {
				dirga(root, dir+ent.Name(), regex, filepaths, fsizes, fmodsecs)
			} else {
				fipa := dir + ent.Name()
				fipa = fipa[len(root):]
				if regex.MatchString(fipa) {
					info, infoe := ent.Info()
					if infoe == nil {
						*filepaths = append(*filepaths, dir+ent.Name())
						*fsizes = append(*fsizes, info.Size())
						*fmodsecs = append(*fmodsecs, info.ModTime().Unix())
					}
				}
			}
		}
	}
	return ene
}

// dir star match get all filename size modtime;;
func dismga(root, dir s, sme s, filepaths *[]string, fsizes, fmodsecs *[]int64) error {
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || 0x8000000 == ent.Type() {
				dismga(root, dir+ent.Name(), sme, filepaths, fsizes, fmodsecs)
			} else {
				fipa := dir + ent.Name()
				fipa = fipa[len(root):]
				if sm(sme, fipa) {
					info, infoe := ent.Info()
					if infoe == nil {
						*filepaths = append(*filepaths, dir+ent.Name())
						*fsizes = append(*fsizes, info.Size())
						*fmodsecs = append(*fmodsecs, info.ModTime().Unix())
					}
				}
			}
		}
	}
	return ene
}

// func distd(path string) string {
// 	path += "/"
// 	return regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, PS)
// }

// dir standardnise
func distd(path string) string {
	if path == "" {
		return ""
	}
	if path == "." || path == "./" || path == ".\\" {
		path, _ = os.Getwd()
	} else if path == ".." || path == "../" || path == "..\\" {
		workdir, _ := os.Getwd()
		path = workdir[:strings.LastIndexAny(workdir, "/\\")]
	}
	if strings.Index(path, "/../") != -1 || strings.Index(path, "/./") != -1 {
		path = paa(path)
	}
	re := regexp.MustCompile("[ ]*[/\\\\]+[ ]*")
	path = re.ReplaceAllString(path, "/")
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	ls := strings.Split(path, "/")
	for i, l := range ls {
		if i == 0 {
			if len(l) == 2 && l[1] == ':' {
				ls[i] = strings.ToUpper(ls[i])
				continue
			}
		}
		ls[i] = finastd(l)
	}
	return strings.Join(ls, "/")
}

func dird(path string) []fs.DirEntry {
	des, _ := os.ReadDir(path)
	return des
}

// current work dir
func dicur() string {
	appdir, _ := os.Getwd()
	appdir = strings.Replace(appdir, "\\", "/", -1)
	if appdir[len(appdir)-1] != '/' {
		appdir += "/"
	}
	return appdir
}

// dir current name
func dicn() string {
	appdir, _ := os.Getwd()
	appdir = strings.Replace(appdir, "\\", "/", -1)
	appdir = str(appdir, "/\\")
	p := strings.LastIndex(appdir, "/")
	if p != -1 {
		return appdir[p+1:]
	} else {
		return "empty_current_name"
	}
}

func disded(pa s) s {
	pa = strs(pa)
	if len(pa) > 0 {
		if !(pa[len(pa)-1] == '/' || pa[len(pa)-1] == '\\') {
			pa += "/"
		}
		return pa
	} else {
		return pa
	}
}

func diall(dipa s, dof func(path string, isdir, islink bool, di fs.DirEntry) int) int {
	dipa = disded(dipa)
	dis, die := os.ReadDir(dipa)
	if die == nil {
		for _, di := range dis {
			if di.IsDir() {
				dorl := dof(dipa+di.Name()+"/", true, false, di)
				if dorl != 0 {
					return dorl
				}
				dirl := diall(dipa+di.Name(), dof)
				if dirl != 0 {
					return dirl
				}
			} else {
				dorl := dof(dipa+"/"+di.Name(), false, di.Type()&os.ModeSymlink != 0, di)
				if dorl != 0 {
					return dorl
				}
			}
		}
	} else {
		pq("die", die)
	}
	return 0
}

// dir exist;
func die(path string) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return false
	} else {
		return fi.IsDir()
	}
}

// dir sub dirs
func disbd(dir string) (subdir []string) {
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() {
				subdir = append(subdir, dir+ent.Name()+"/")
			} else {
				if 0x8000000 == ent.Type() {
					if die(dir + ent.Name() + "/") {
						subdir = append(subdir, dir+ent.Name()+"/")
					}
				}
			}
		}
	} else {
		Lp(ene)
	}
	return subdir
}

// dir sub files
func disbf(dir string) (subfile []string) {
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if !ent.IsDir() == false {
				if 0x8000000 == ent.Type() {
					if fie(dir + ent.Name()) {
						subfile = append(subfile, dir+ent.Name())
					}
				} else {
					subfile = append(subfile, dir+ent.Name())
				}
			}
		}
	}
	return subfile
}

// dir sub all names
func disba(dir string) (subname []string) {
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if !ent.IsDir() {
				if 0x8000000 == ent.Type() {
					if fie(dir + ent.Name()) {
						subname = append(subname, dir+ent.Name())
					} else {
						subname = append(subname, dir+ent.Name()+"/")
					}
				} else {
					subname = append(subname, dir+ent.Name())
				}
			} else {
				subname = append(subname, dir+ent.Name()+"/")
			}
		}
	}
	return subname
}

// dir get all
func dia(dir s) (af []string) {
	diall(dir, func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if bdir == false {
			af = append(af, pa)
		}
		return 0
	})
	return af
}

// dir find file;
func diff(dir s, name string) (fullpath s) {
	diall(dir, func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if bdir == false {
			if shs(pa, "/"+name) {
				fullpath = pa
				return 1
			}
		}
		return 0
	})
	return fullpath
}

// dir regex find;
func dirf(dir s, namerx string) (fullpath s) {
	namere, er := regexp.Compile(namerx)
	if er != nil {
		return ""
	}
	diall(dir, func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if namere.MatchString(pa) {
			fullpath = pa
			return 1
		}
		return 0
	})
	return fullpath
}

// dirs find file;
func disff(dirs []s, name string) (fullpath s) {
	for _, di := range dirs {
		diall(di, func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
			if bdir == false {
				if shs(pa, "/"+name) {
					fullpath = pa
					return 1
				}
			}
			return 0
		})
	}
	return fullpath
}

// dirs regex find;
func disrf(dirs []s, namerx string) (fullpath s) {
	namere, er := regexp.Compile(namerx)
	if er != nil {
		return ""
	}
	for _, di := range dirs {
		diall(di, func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
			if namere.MatchString(pa) {
				fullpath = pa
				return 1
			}
			return 0
		})
	}
	return fullpath
}

// dir node find file;
func dinff(dir s, name, rootname string) (fullpath s) {
	if dir == "" || dir == "." {
		dir = dicur()
	}
	if dir == "/" && runtime.GOOS == "windows" {
		cu := dicur()
		dir = cu[:sia(cu, "\\/")+1]
	}
	dinas := srs(dir, "[/\\\\]+")
	rtdir := ""
	for i := len(dinas); i >= 0; i -= 1 {
		if fie(sjoin(dinas[:i], "/") + "/" + name) {
			return sjoin(dinas[:i], "/") + "/" + name
		}
		if rootname != "" && rootname == dinas[i-1] {
			rtdir = sjoin(dinas[:i], "/") + "/"
			break
		}
	}
	pq("rtdir", rtdir, "name", name)
	diall(rtdir, func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if bdir == false {
			if shs(pa, "/"+name) {
				fullpath = pa
				pq("fullpath", fullpath)
				return 1
			}
		}
		return 0
	})
	return fullpath
}

// dir node find ;
func dinrf(dir s, namerx, rootname string) (fullpath s) {
	if dir == "" || dir == "." {
		dir = dicur()
	}
	if dir == "/" && runtime.GOOS == "windows" {
		cu := dicur()
		dir = cu[:sia(cu, "\\/")+1]
	}
	namere, er := regexp.Compile(namerx)
	if er != nil {
		return ""
	}
	dinas := srs(dir, "[/\\\\]+")
	for i := len(dinas) - 1; i >= 0; i -= 1 {
		fps := disba(sjoin(dinas[:i], "/") + "/")
		for _, fp := range fps {
			if namere.MatchString(fp) {
				return fp
			}
		}
		if rootname != "" && rootname == dinas[i] {
			break
		}
	}
	diall(dir, func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		pq("pa", pa, "bdir", bdir)
		if bdir == false {
			if namere.MatchString(pa) {
				fullpath = pa
				pq("fullpath", fullpath)
				return 1
			}
		}
		return 0
	})
	return fullpath
}

// dir env find name;
func diefn(name string) (fullpath s) {
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]")
		for _, pa := range pals {
			if pae(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	diall(dicur(), func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if shs(pa, "/"+name) {
			fullpath = pa
			return 1
		}
		return 0
	})
	return fullpath
}

// dir env regex find name;
func dierf(namerx string) (fullpath s) {
	namere, er := regexp.Compile(namerx)
	if er != nil {
		return ""
	}
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]")
		for _, pa := range pals {
			fps := disba(pa)
			for _, fp := range fps {
				if namere.MatchString(fp) {
					return fp
				}
			}
		}
	}
	es = es[:0]
	diall(dicur(), func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if namere.MatchString(pa) {
			fullpath = pa
			return 1
		}
		return 0
	})
	return fullpath
}

// dir env find file;
func dieff(name string) (fullpath s) {
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]")
		for _, pa := range pals {
			if fie(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	diall(dicur(), func(pa s, bdir bool, blk bool, die fs.DirEntry) int {
		if bdir == false {
			if shs(pa, "/"+name) {
				fullpath = pa + "/" + name
				return 1
			}
		}
		return 0
	})
	return fullpath
}

// bytes first unicode rune
func fu(v any, pos int) (unichar rune, newppos int) {
	var data []byte
	switch v.(type) {
	case string:
		data = []byte(v.(string))
	case []byte:
		data = v.([]byte)
	default:
		panic("input data should be utf8 text")
	}
	utf8_byte_mask := int32(0x3f)
	datai := pos
	unicharoplen := 0
	for datai < len(data) {
		lead := data[datai]
		// 0xxxxxxx -> U+0000..U+007F
		if lead < 0x80 {
			unichar = int32(lead)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, pos + unicharoplen
		} else if (lead-0xC0) < 0x20 && len(data) >= 2 && (data[1]&0xc0) == 0x80 {
			// 110xxxxx -> U+0080..U+07FF
			unichar = ((int32(lead) & ^int32(0xC0)) << 6) | (int32(data[1]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, pos + unicharoplen
		} else if (lead-0xE0) < 0x10 && len(data) >= 3 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 {
			// 1110xxxx -> U+0800-U+FFFF
			unichar = ((int32(lead) & ^int32(0xE0)) << 12) | ((int32(data[1]) & utf8_byte_mask) << 6) | (int32(data[2]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, pos + unicharoplen
		} else if (lead-0xF0) < 0x08 && len(data) >= 4 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 && (data[3]&0xc0) == 0x80 {
			// 11110xxx -> U+10000..U+10FFFF
			unichar = ((int32(lead) & ^int32(0xF0)) << 18) | ((int32(data[1]) & utf8_byte_mask) << 12) | ((int32(data[2]) & utf8_byte_mask) << 6) | (int32(data[3]) & utf8_byte_mask)
			unicharoplen = 4
			return unichar, pos + unicharoplen
		} else {
			// 10xxxxxx or 11111xxx -> invalid
			datai += 1
			return 0, 0
		}
	}
	return 0, 0
}

// bytes first unicode rune
func zfu(data []byte) (unichar rune, unicharoplen int) {
	utf8_byte_mask := int32(0x3f)
	datai := 0
	for datai < len(data) {
		lead := data[datai]
		// 0xxxxxxx -> U+0000..U+007F
		if lead < 0x80 {
			unichar = int32(lead)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xC0) < 0x20 && len(data) >= 2 && (data[1]&0xc0) == 0x80 {
			// 110xxxxx -> U+0080..U+07FF
			unichar = ((int32(lead) & ^int32(0xC0)) << 6) | (int32(data[1]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xE0) < 0x10 && len(data) >= 3 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 {
			// 1110xxxx -> U+0800-U+FFFF
			unichar = ((int32(lead) & ^int32(0xE0)) << 12) | ((int32(data[1]) & utf8_byte_mask) << 6) | (int32(data[2]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xF0) < 0x08 && len(data) >= 4 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 && (data[3]&0xc0) == 0x80 {
			// 11110xxx -> U+10000..U+10FFFF
			unichar = ((int32(lead) & ^int32(0xF0)) << 18) | ((int32(data[1]) & utf8_byte_mask) << 12) | ((int32(data[2]) & utf8_byte_mask) << 6) | (int32(data[3]) & utf8_byte_mask)
			unicharoplen = 4
			return unichar, unicharoplen
		} else {
			// 10xxxxxx or 11111xxx -> invalid
			datai += 1
			return 0, 0
		}
	}
	return 0, 0
}

// string first unicode rune
func sfu(data s) (unichar rune, unicharoplen int) {
	utf8_byte_mask := int32(0x3f)
	datai := 0
	for datai < len(data) {
		lead := data[datai]
		// 0xxxxxxx -> U+0000..U+007F
		if lead < 0x80 {
			unichar = int32(lead)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xC0) < 0x20 && len(data) >= 2 && (data[1]&0xc0) == 0x80 {
			// 110xxxxx -> U+0080..U+07FF
			unichar = ((int32(lead) & ^int32(0xC0)) << 6) | (int32(data[1]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xE0) < 0x10 && len(data) >= 3 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 {
			// 1110xxxx -> U+0800-U+FFFF
			unichar = ((int32(lead) & ^int32(0xE0)) << 12) | ((int32(data[1]) & utf8_byte_mask) << 6) | (int32(data[2]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xF0) < 0x08 && len(data) >= 4 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 && (data[3]&0xc0) == 0x80 {
			// 11110xxx -> U+10000..U+10FFFF
			unichar = ((int32(lead) & ^int32(0xF0)) << 18) | ((int32(data[1]) & utf8_byte_mask) << 12) | ((int32(data[2]) & utf8_byte_mask) << 6) | (int32(data[3]) & utf8_byte_mask)
			unicharoplen = 4
			return unichar, unicharoplen
		} else {
			// 10xxxxxx or 11111xxx -> invalid
			datai += 1
			return 0, 0
		}
	}
	return 0, 0
}

// etymon map
var etymonm *cmap[int16]

// load etymon map
func loadetymonm() *cmap[int16] {
	if etymonm == nil {
		etymonm = newcmap[int16]()
		pa := envff("walog_wdm_etymons.txt")
		ctt := fir(pa)
		lis := strings.Split(string(ctt), "\n")
		for _, li := range lis {
			li = strings.Trim(li, " \r\n\t ")
			if li == "" {
				continue
			}
			tbs := ssp(li, "\t")
			if len(tbs) == 1 {
				etymonm.Put([]byte(tbs[0]), 0)
			} else {
				etymonm.Put([]byte(tbs[0]), sd2(tbs[1]))
			}
		}
	}
	return etymonm
}

// word map
var wdm *cmap[int16]

func loadwdm() *cmap[int16] {
	if wdm == nil {
		wdm = newcmap[int16]()
		pa := envff("walog_wdm_words.txt")
		ctt := fir(pa)
		lis := strings.Split(string(ctt), "\n")
		for _, li := range lis {
			li = strings.Trim(li, " \r\n\t ")
			if li == "" {
				continue
			}
			tbs := ssp(li, "\t")
			if len(tbs) == 1 {
				wdm.Put([]byte(tbs[0]), 0)
			} else {
				wdm.Put([]byte(tbs[0]), sd2(tbs[1]))
			}
		}
	}
	return wdm
}

// text split to word chain;nil have error;
func t2wc(text []byte) (wds []z) {
	i := 0
	for i < len(text) {
		pit := wdm.Prematch(text[i:])
		maxpriority := d2mi
		curk := z{}
		for pit.Next() {
			k := pit.Key()
			if pit.Val() > maxpriority {
				curk = k
			}
		}
		if maxpriority != -1 {
			wds = append(wds, curk)
			i += len(curk)
		} else {
			uc, ucl := zfu(text[i:])
			if ucl > 0 {
				wds = append(wds, z(s([]rune{uc})))
				i += ucl
			} else {
				return nil
			}
		}
	}
	return wds
}

// text to word map
func t2wm(text string) (oa map[s]bool) {
	if wdm == nil {
		loadwdm()
	}
	bEnLeterLowUpperSep := false
	rl := make(map[string]bool, 0)
	txtls := cnenptsre.Split(text, -1)
	for _, txt := range txtls {
		txtu := []rune(txt)
		tseg := []rune{}
		preid := -1
		for ti := 0; ti < len(txtu); ti += 1 {
			u := txtu[ti]
			if u == '\x00' {
				continue
			}
			if u == '-' {
				if len(tseg) > 0 {
					t2wm_cwsp(preid, tseg, rl, bEnLeterLowUpperSep)
					tseg = tseg[:0]
				}
				if ti+1 < len(txtu) && unicode.IsNumber(txtu[ti+1]) {
					if ti-1 >= 0 && unicode.IsNumber(txtu[ti-1]) {

					} else {
						preid = 1
						tseg = append(tseg, u)
					}
				}
			} else if u == '.' {
				if preid == 1 {
					if ti+1 < len(txtu) && unicode.IsNumber(txtu[ti+1]) {
						tseg = append(tseg, u)
					} else {
						if len(tseg) > 0 {
							t2wm_cwsp(preid, tseg, rl, bEnLeterLowUpperSep)
							tseg = tseg[:0]
						}
					}
				} else {
					if len(tseg) > 0 {
						t2wm_cwsp(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
			} else if unicode.IsNumber(u) {
				if preid != 1 {
					if len(tseg) > 0 {
						t2wm_cwsp(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 1
				tseg = append(tseg, u)
			} else if unicode.IsLower(u) || unicode.IsUpper(u) {
				if preid != 2 {
					if len(tseg) > 0 {
						t2wm_cwsp(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 2
				tseg = append(tseg, u)
				if len(tseg) == 1 {
					if unicode.IsUpper(u) {
						hasnum := false
						var ti2 int
						for ti2 = ti + 1; ti2 < len(txtu); {
							if unicode.IsUpper(txtu[ti2]) {
								ti2 += 1
							} else if unicode.IsNumber(txtu[ti2]) {
								ti2 += 1
								hasnum = true
							} else {
								break
							}
						}
						if hasnum {
							if ti2 == len(txtu) || ti2 < len(txtu) && !unicode.IsLower(txtu[ti2]) {
								tseg = append(tseg, txtu[ti+1:ti2]...)
								rl[string(tseg)] = true
								tseg = tseg[:0]
								ti = ti2
							}
						}
					}
				}
			} else {
				if preid != 3 {
					if len(tseg) > 0 {
						t2wm_cwsp(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 3
				tseg = append(tseg, u)
			}
		}
		if len(tseg) > 0 {
			t2wm_cwsp(preid, tseg, rl, bEnLeterLowUpperSep)
		}
	}
	return rl
}

// deal combi word seporate;
func t2wm_cwsp(tid int, tseg []rune, rl map[string]bool, bEnLeterLowUpperSep bool) error {
	switch tid {
	case 1:
		rl[string(tseg)] = true
	case 2:
		//大写开头词，连续大写词分离，第一个是连续小写词分离
		i := 0
		baddwordd := false
	doagain:
		for i < len(tseg) && bEnLeterLowUpperSep {
			if i == 0 {
				kk := []rune{}
				kk = append(kk, tseg[i])
				i += 1
				dlower := false
				for i < len(tseg) && unicode.IsLower(tseg[i]) {
					kk = append(kk, tseg[i])
					dlower = true
					i += 1
				}
				if dlower {
					rl[strings.ToLower(string(kk))] = true
					baddwordd = true
					goto doagain
				}
				dupper := false
				for i < len(tseg) && unicode.IsUpper(tseg[i]) {
					kk = append(kk, tseg[i])
					dupper = true
					i += 1
				}
				if dupper {
					if i < len(tseg) {
						rl[strings.ToLower(string(kk[:len(kk)-1]))] = true
						baddwordd = true
						i -= 1
					} else {
						rl[strings.ToLower(string(kk))] = true
						baddwordd = true
					}
					goto doagain
				}
			} else {
				kk := []rune{}
				kk = append(kk, tseg[i])
				i += 1
				dlower := false
				for i < len(tseg) && unicode.IsLower(tseg[i]) {
					kk = append(kk, tseg[i])
					dlower = true
					i += 1
				}
				if dlower {
					rl[strings.ToLower(string(kk))] = true
					baddwordd = true
					goto doagain
				}
				dupper := false
				for i < len(tseg) && unicode.IsUpper(tseg[i]) {
					kk = append(kk, tseg[i])
					dupper = true
					i += 1
				}
				if dupper {
					if i < len(tseg) {
						rl[strings.ToLower(string(kk[:len(kk)-1]))] = true
						baddwordd = true
						i -= 1
					} else {
						rl[strings.ToLower(string(kk))] = true
						baddwordd = true
					}
					goto doagain
				}
			}
		}
		if baddwordd == false {
			if len(tseg) <= 256 {
				rl[strings.ToLower(string(tseg))] = true
			} else {
				rl[strings.ToLower(string(tseg))[:256]] = true
			}
		}
	case 3:
		text := []byte(string(tseg))
		i := 0
		for i < len(text) {
			pit := wdm.Prematch(text[i:])
			maxpriority := d2mi
			curk := z{}
			for pit.Next() {
				k := pit.Key()
				if pit.Val() > maxpriority {
					curk = k
				}
			}
			if maxpriority != -1 {
				rl[string(curk)] = true
				i += len(curk)
			} else {
				uc, ucl := zfu(text[i:])
				if ucl > 0 {
					rl[s([]rune{uc})] = true
					i += ucl
				} else {
					return e("text s ot utf8 charset")
				}
			}
		}
	}
	return nil
}

// indexer algorthm
type Indexer[T any] interface {
	Get(key s) Idser                                //Get key Idser
	Getc(key s, val f) Idser                        //Get key value combine key Idser
	GetRng(key s, min float64, max float64) []Idser //Get key value range combine key Idser
	GetOr(key ...s) Idser                           //Get keys or Idser
	NewIter() Iter[T]
}

// Idser can append prefind nextfind
type Idser interface {
	Append(id uint64) error
	SeekFront() bool
	SeekEnd() bool
	Prefind(id uint64) uint64
	Nextfind(id uint64) uint64
}

func index[T any](ir Indexer[T], id uint64, words ...string) (er error) {
	for _, wd := range words {
		eqp := si(wd, "=")
		if eqp != -1 {
			w := wd[:eqp]
			v := wd[eqp+1:]
			er = ir.Get(w).Append(id)
			if er != nil {
				break
			}
			er = ir.Get(v).Append(id)
			if er != nil {
				break
			}
			er = ir.Getc(w, sf(v)).Append(id)
			if er != nil {
				break
			}
		} else {
			er = ir.Get(wd).Append(id)
			if er != nil {
				break
			}
		}
	}
	return er
}

type Iter[T any] interface {
	AddAnd(...Idser) bool
	AddNot(...Idser) bool
	Next() bool
	Key() s
	Value() T
}

func indexfind[T any](ir Indexer[T], words ...string) (it Iter[T]) {
	/*
		支持：
			dd ee dd qq|ww -word3 a>7 b<9 4>d 99<tt 3<c<9 -33>e>22
	*/
	it = ir.NewIter()
	for _, wd := range words {
		if len(wd) > 0 {
			var kna, vmax, vmin string
			if wd[0] == '-' {
				wd = wd[1:]
				if strings.Index(wd, "<") != -1 {
					cs := strings.Split(wd, "<")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[0]
						kna = cs[1]
						vmax = cs[2]
					}
					it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, ">") != -1 {
					cs := strings.Split(wd, ">")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
						} else {
							kna = cs[1]
							vmax = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[2]
						kna = cs[1]
						vmax = cs[0]
					}
					it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, "=") != -1 {
					cs := strings.Split(wd, "=")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
							vmax = cs[0]
						}
						it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
					} else if len(cs) == 3 {
						if cs[1] == "" {
							if isns(cs[2]) {
								kna = cs[0]
								vmin = cs[2]
								vmax = cs[2]
							} else {
								kna = cs[2]
								vmin = cs[0]
								vmax = cs[0]
							}
							it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
						}
					}
				} else if strings.Index(wd, "|") != -1 {
					cs := strings.Split(wd, "|")
					it.AddNot(ir.GetOr(cs...))
				} else {
					it.AddNot(ir.Get(wd))
				}
			} else {
				if strings.Index(wd, "<") != -1 {
					cs := strings.Split(wd, "<")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[0]
						kna = cs[1]
						vmax = cs[2]
					}
					it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, ">") != -1 {
					cs := strings.Split(wd, ">")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
						} else {
							kna = cs[1]
							vmax = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[2]
						kna = cs[1]
						vmax = cs[0]
					}
					it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, "=") != -1 {
					cs := strings.Split(wd, "=")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
							vmax = cs[0]
						}
						it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
					} else if len(cs) == 3 {
						if cs[1] == "" {
							if isns(cs[2]) {
								kna = cs[0]
								vmin = cs[2]
								vmax = cs[2]
							} else {
								kna = cs[2]
								vmin = cs[0]
								vmax = cs[0]
							}
							it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
						}
					}
				} else if strings.Index(wd, "|") != -1 {
					cs := strings.Split(wd, "|")
					it.AddAnd(ir.GetOr(cs...))
				} else {
					it.AddAnd(ir.Get(wd))
				}
			}
		}
	}
	return it
}

// any to hex
func he(a any) string {
	switch v := a.(type) {
	case int8:
		return fmt.Sprintf("%x", uint8(v))
	case int16:
		return fmt.Sprintf("%x", uint16(v))
	case int32:
		return fmt.Sprintf("%x", uint32(v))
	case int64:
		return fmt.Sprintf("%x", uint64(v))
	case int:
		return fmt.Sprintf("%x", uint(v))
	case uint8, uint16, uint32, uint64, uint:
		return fmt.Sprintf("%x", v)
	case float64:
		return fmt.Sprintf("%x", math.Float64bits(v))
	case float32:
		return fmt.Sprintf("%x", math.Float32bits(v))
	case s:
		return hex.EncodeToString(z(v))
	case z:
		return hex.EncodeToString(z(v))
	default:
		E("uknown type:", ts(v))
	}
	return ""
}

// os.args have
func agh(a s) bool {
	for i := 1; i < len(os.Args); i += 1 {
		if os.Args[i] == a || os.Args[i] == "-"+a || os.Args[i] == "--"+a {
			return true
		}
	}
	return false
}

// os.args key= value
func agv(k s) s {
	for i := 1; i < len(os.Args); i += 1 {
		if shp(os.Args[i], k+"=") {
			return os.Args[i][len(k+"="):]
		}
	}
	return ""
}

// os.args key= all value
func agvs(k s) (av []s) {
	for i := 1; i < len(os.Args); i += 1 {
		if shp(os.Args[i], k+"=") {
			av = append(av, os.Args[i][len(k+"="):])
		}
	}
	return av
}

// author:wlb github/runsys email:iwlb@outlook.com create at:20250620T151011
// binary tree implement.
type btree[T any] struct {
	v     T
	left  *btree[T]
	right *btree[T]
}

func (bt *btree[T]) put(cmp func(a, b T) int, v T) bool {
	cur := bt
	for {
		cmprl := cmp(cur.v, v)
		if cmprl < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				cur.right = &btree[T]{v: v}
				return true
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				cur.left = &btree[T]{v: v}
				return true
			}
		} else {
			cur.v = v
			return true
		}
	}
	return false
}

func (bt *btree[T]) get(cmp func(a, b T) int, fd T) (nd *btree[T]) {
	if bt == nil {
		return nd
	}
	cur := bt
	for {
		cmprl := cmp(cur.v, fd)
		if cmprl < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				return nd
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				return nd
			}
		} else {
			return cur
		}
	}
	return nd
}

// return new root node;
func (bt *btree[T]) del(cmp func(a, b T) int, fd T) (rt *btree[T]) {
	if bt == nil {
		return nil
	}
	var cpl, cpr *btree[T]
	cur := bt
	for {
		cmprl := cmp(cur.v, fd)
		if cmprl < 0 {
			if cur.right != nil {
				cpl = nil
				cpr = cur
				cur = cur.right
			} else {
				return bt
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cpl = cur
				cpr = nil
				cur = cur.left
			} else {
				return bt
			}
		} else {
			if cur.left == nil && cur.right != nil {
				if cpl != nil {
					cpl.left = cur.right
				} else if cpr != nil {
					cpr.right = cur.right
				} else {
					return cur.right
				}
			} else if cur.left != nil && cur.right == nil {
				if cpl != nil {
					cpl.left = cur.left
				} else if cpr != nil {
					cpr.right = cur.left
				} else {
					return cur.left
				}
			} else if cur.left == nil && cur.right == nil {
				if cpl != nil {
					cpl.left = nil
				} else if cpr != nil {
					cpr.right = nil
				} else {
					return nil
				}
			} else {
				cu := cur.left
				for cu.right != nil {
					cu = cu.right
				}
				cu.right = cur.right.left
				cur.right.left = cur.left
				if cpl != nil {
					cpl.left = cur.right
				} else if cpr != nil {
					cpr.right = cur.right
				} else {
					return cur.right
				}
			}
			return bt
		}
	}
	return bt
}

type btiter[T any] struct {
	bc  []*btree[T] //btree chain
	cur *btree[T]
	fd  T
	cmp func(a, b T) int
}

func newbtiter[T any](bc []*btree[T], fd T, cmp func(a, b T) int) (bi *btiter[T]) {
	bi = &btiter[T]{bc: bc, fd: fd, cmp: cmp}
	return bi
}

func (bi *btiter[T]) next() bool {
	if len(bi.bc) == 0 {
		return false
	}
	if bi.cmp(bi.bc[len(bi.bc)-1].v, bi.fd) < 0 {
		return false
	}
	bi.cur = bi.bc[len(bi.bc)-1]
	if bi.bc[len(bi.bc)-1].right == nil {
		bi.bc = bi.bc[:len(bi.bc)-1]
		return true
	} else if bi.bc[len(bi.bc)-1].right != nil {
		n := len(bi.bc)
		cu := bi.bc[len(bi.bc)-1].right
		bi.bc = append(bi.bc, cu)
		for cu.left != nil {
			bi.bc = append(bi.bc, cu.left)
			cu = cu.left
		}
		bi.bc = append(bi.bc[:n-1], bi.bc[n:]...)
		return true
	}
	return false
}

func (bi *btiter[T]) value() (v *btree[T]) {
	return bi.cur
}

// if fd==root btiterator all;
func (bt *btree[T]) newiter(cmp func(a, b T) int, fd T) (bi *btiter[T]) {
	cur := bt
	for cur != nil {
		cr := cmp(cur.v, fd)
		if cr < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				break
			}
		} else if cr > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				break
			}
		} else {
			break
		}
	}
	cu := cur
	bc := []*btree[T]{}
	bc = append(bc, cu)
	for cu.left != nil {
		bc = append(bc, cu.left)
		cu = cu.left
	}
	return newbtiter(bc, fd, cmp)
}

// btree back iterrator
type btbiter[T any] struct {
	bc  []*btree[T] //btree chain
	cur *btree[T]
	fd  T
	cmp func(a, b T) int
}

func newbtbiter[T any](bc []*btree[T], fd T, cmp func(a, b T) int) (bi *btbiter[T]) {
	bi = &btbiter[T]{bc: bc, fd: fd, cmp: cmp}
	return bi
}

func (bi *btbiter[T]) next() bool {
	if len(bi.bc) == 0 {
		return false
	}
	if bi.cmp(bi.bc[len(bi.bc)-1].v, bi.fd) > 0 {
		return false
	}
	bi.cur = bi.bc[len(bi.bc)-1]
	if bi.bc[len(bi.bc)-1].left == nil {
		bi.bc = bi.bc[:len(bi.bc)-1]
		return true
	} else if bi.bc[len(bi.bc)-1].left != nil {
		n := len(bi.bc)
		cu := bi.bc[len(bi.bc)-1].left
		bi.bc = append(bi.bc, cu)
		for cu.right != nil {
			bi.bc = append(bi.bc, cu.right)
			cu = cu.right
		}
		bi.bc = append(bi.bc[:n-1], bi.bc[n:]...)
		return true
	}
	return false
}

func (bi *btbiter[T]) value() (v *btree[T]) {
	return bi.cur
}

// back iter
func (bt *btree[T]) newbiter(cmp func(a, b T) int, fd T) (bi *btbiter[T]) {
	cur := bt
	bc := []*btree[T]{}
	bc = append(bc, cur)
	for cur != nil {
		cr := cmp(cur.v, fd)
		if cr < 0 {
			if cur.right != nil {
				cur = cur.right
				bc = append(bc, cur)
			} else {
				break
			}
		} else if cr > 0 {
			if cur.left != nil {
				cur = cur.left
				bc = append(bc, cur)
			} else {
				break
			}
		} else {
			break
		}
	}
	return newbtbiter(bc, fd, cmp)
}

func g0(as ...any) (r any) {
	return as[0]
}
func g1(as ...any) (r any) {
	return as[1]
}
func g2(as ...any) (r any) {
	return as[2]
}
func g3(as ...any) (r any) {
	return as[3]
}

func g4(as ...any) (r any) {
	return as[4]
}
func g5(as ...any) (r any) {
	return as[5]
}

func g0s(as ...any) (r s) {
	return as[0].(s)
}
func g1s(as ...any) (r s) {
	return as[1].(s)
}
func g2s(as ...any) (r s) {
	return as[2].(s)
}
func g3s(as ...any) (r s) {
	return as[3].(s)
}

func g4s(as ...any) (r s) {
	return as[4].(s)
}
func g5s(as ...any) (r s) {
	return as[5].(s)
}

func g0z(as ...any) (r z) {
	return as[0].(z)
}
func g1z(as ...any) (r z) {
	return as[1].(z)
}
func g2z(as ...any) (r z) {
	return as[2].(z)
}
func g3z(as ...any) (r z) {
	return as[3].(z)
}

func g4z(as ...any) (r z) {
	return as[4].(z)
}
func g5z(as ...any) (r z) {
	return as[5].(z)
}

func g0I(as ...any) (r I) {
	return as[0].(I)
}

func g1I(as ...any) (r I) {
	return as[1].(I)
}
func g2I(as ...any) (r I) {
	return as[2].(I)
}
func g3I(as ...any) (r I) {
	return as[3].(I)
}

func g4I(as ...any) (r I) {
	return as[4].(I)
}
func g5I(as ...any) (r I) {
	return as[5].(I)
}

func g0U(as ...any) (r U) {
	return as[0].(U)
}
func g1U(as ...any) (r U) {
	return as[1].(U)
}
func g2U(as ...any) (r U) {
	return as[2].(U)
}
func g3U(as ...any) (r U) {
	return as[3].(U)
}

func g4U(as ...any) (r U) {
	return as[4].(U)
}
func g5U(as ...any) (r U) {
	return as[5].(U)
}

func g0d(as ...any) (r d) {
	return as[0].(d)
}
func g1d(as ...any) (r d) {
	return as[1].(d)
}
func g2d(as ...any) (r d) {
	return as[2].(d)
}
func g3d(as ...any) (r d) {
	return as[3].(d)
}
func g4d(as ...any) (r d) {
	return as[4].(d)
}
func g5d(as ...any) (r d) {
	return as[5].(d)
}

func g0d4(as ...any) (r d4) {
	return as[0].(d4)
}
func g1d4(as ...any) (r d4) {
	return as[1].(d4)
}
func g2d4(as ...any) (r d4) {
	return as[2].(d4)
}
func g3d4(as ...any) (r d4) {
	return as[3].(d4)
}
func g4d4(as ...any) (r d4) {
	return as[4].(d4)
}
func g5d4(as ...any) (r d4) {
	return as[5].(d4)
}

func g0d2(as ...any) (r d2) {
	return as[0].(d2)
}
func g1d2(as ...any) (r d2) {
	return as[1].(d2)
}
func g2d2(as ...any) (r d2) {
	return as[2].(d2)
}
func g3d2(as ...any) (r d2) {
	return as[3].(d2)
}
func g4d2(as ...any) (r d2) {
	return as[4].(d2)
}
func g5d2(as ...any) (r d2) {
	return as[5].(d2)
}

func g0dd(as ...any) (r dd) {
	return as[0].(dd)
}
func g1dd(as ...any) (r dd) {
	return as[1].(dd)
}
func g2dd(as ...any) (r dd) {
	return as[2].(dd)
}
func g3dd(as ...any) (r dd) {
	return as[3].(dd)
}
func g4dd(as ...any) (r dd) {
	return as[4].(dd)
}
func g5dd(as ...any) (r dd) {
	return as[5].(dd)
}

func g0u(as ...any) (r u) {
	return as[0].(u)
}
func g1u(as ...any) (r u) {
	return as[1].(u)
}
func g2u(as ...any) (r u) {
	return as[2].(u)
}
func g3u(as ...any) (r u) {
	return as[3].(u)
}
func g4u(as ...any) (r u) {
	return as[4].(u)
}
func g5u(as ...any) (r u) {
	return as[5].(u)
}

func g0u4(as ...any) (r u4) {
	return as[0].(u4)
}
func g1u4(as ...any) (r u4) {
	return as[1].(u4)
}
func g2u4(as ...any) (r u4) {
	return as[2].(u4)
}
func g3u4(as ...any) (r u4) {
	return as[3].(u4)
}
func g4u4(as ...any) (r u4) {
	return as[4].(u4)
}
func g5u4(as ...any) (r u4) {
	return as[5].(u4)
}

func g0u2(as ...any) (r u2) {
	return as[0].(u2)
}
func g1u2(as ...any) (r u2) {
	return as[1].(u2)
}
func g2u2(as ...any) (r u2) {
	return as[2].(u2)
}
func g3u2(as ...any) (r u2) {
	return as[3].(u2)
}
func g4u2(as ...any) (r u2) {
	return as[4].(u2)
}
func g5u2(as ...any) (r u2) {
	return as[5].(u2)
}

func g0uu(as ...any) (r uu) {
	return as[0].(uu)
}
func g1uu(as ...any) (r uu) {
	return as[1].(uu)
}
func g2uu(as ...any) (r uu) {
	return as[2].(uu)
}
func g3uu(as ...any) (r uu) {
	return as[3].(uu)
}
func g4uu(as ...any) (r uu) {
	return as[4].(uu)
}
func g5uu(as ...any) (r uu) {
	return as[5].(uu)
}

func g0b(as ...any) (r bool) {
	return as[0].(bool)
}
func g1b(as ...any) (r bool) {
	return as[1].(bool)
}
func g2b(as ...any) (r bool) {
	return as[2].(bool)
}
func g3b(as ...any) (r bool) {
	return as[3].(bool)
}

func g4b(as ...any) (r bool) {
	return as[4].(bool)
}
func g5b(as ...any) (r bool) {
	return as[5].(bool)
}

//需要一个有时间,有空间,有关系链接, 食物时间线的一个数据库;

// wmap word map key value;
type word string

func w1clo(ws []word) (r []word) {
	for _, w := range ws {
		r = append(r, w)
	}
	return r
}

// word map;
type wmap[V any] struct {
	Root *btree[*wmitem[V]]
}

type wmitem[V any] struct {
	ek []word
	v  V
	bv bool
	i  *btree[*wmitem[V]] //children
}

func wmitemcmp[V any](a, b *wmitem[V]) int {
	if a.ek[0] < b.ek[0] {
		return -1
	} else if a.ek[0] > b.ek[0] {
		return 1
	} else {
		return 0
	}
}

func newwmap[V any]() *wmap[V] {
	w := &wmap[V]{}
	return w
}

func (w *wmap[V]) put(kb []word, val V) (er error) {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	if w.Root == nil {
		w.Root = &btree[*wmitem[V]]{v: &wmitem[V]{ek: kb, v: val, bv: true, i: nil}}
		return nil
	}
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			cur.put(wmitemcmp, &wmitem[V]{ek: w1clo(ke), v: val, bv: true, i: nil})
			return nil
		} else {
			cur = i
			ke = ke[1:]
		}
	}
	return er
}

func (w *wmap[V]) get(kb []word) (v *btree[*wmitem[V]]) {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			return nil
		} else {
			cur = i
			ke = ke[1:]
		}
	}
	return cur
}

func (w *wmap[V]) del(kb []word) error {
	if len(kb) == 0 {
		return nil
	}
	var cp *btree[*wmitem[V]]
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			return nil
		} else {
			cp = cur
			cur = i
			ke = ke[1:]
		}
	}
	if cp == nil || cur.v.i != nil {
		cur.v.bv = false
		var v V
		cur.v.v = v
		return nil
	} else {
		w.Root = cp.del(wmitemcmp, &wmitem[V]{ek: ke})
		return nil
	}
}

// max match
func (w *wmap[V]) maxma(kb []word) (ma *btree[*wmitem[V]], wrem []word) {
	if len(kb) == 0 {
		return nil, kb
	}
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			return cur, ke
		} else {
			cur = i
			ke = ke[1:]
		}
	}
	return cur, []word{}
}

func (w *wmap[V]) rng(itf func(k []word, v V) bool) int {
	return w.rngc([]word{}, w.Root, itf)
}

// rng  child function;
func (w *wmap[V]) rngc(ws []word, bt *btree[*wmitem[V]], itf func(k []word, v V) bool) int {
	it := bt.newiter(wmitemcmp, nil)
	for it.next() {
		n := len(ws)
		ws = append(ws, it.value().v.ek...)
		if it.value().v.bv {
			itf(ws, it.value().v.v)
		}
		if it.value().v.i != nil {
			rl := w.rngc(ws, it.value().v.i, itf)
			if rl != 0 {
				return rl
			}
		}
		ws = ws[:n]
	}
	return 0
}

// range  beggin from back;
func (w *wmap[V]) rngb(itf func(k []word, v V) bool) int {
	return w.rngbc([]word{}, w.Root, itf)
}

// rngb  child function;
func (w *wmap[V]) rngbc(ws []word, bt *btree[*wmitem[V]], itf func(k []word, v V) bool) int {
	it := bt.newbiter(wmitemcmp, nil)
	for it.next() {
		n := len(ws)
		ws = append(ws, it.value().v.ek...)
		if it.value().v.i != nil {
			rl := w.rngbc(ws, it.value().v.i, itf)
			if rl != 0 {
				return rl
			}
		}
		if it.value().v.bv {
			itf(ws, it.value().v.v)
		}
		ws = ws[:n]
	}
	return 0
}

func (w *wmap[V]) clear() {
	w.Root = nil
}

// type funcs
// value type string
func ts(v any) s {
	if v != nil {
		return reflect.TypeOf(v).String()
	} else {
		return "nil"
	}
}

// type string after 1 dot;
func tsa1(v any) s {
	if v != nil {
		str := reflect.TypeOf(v).String()
		p := strings.Index(str, ".")
		if p == -1 {
			return ""
		} else {
			return str[p+1:]
		}
	} else {
		return "nil"
	}
}

// type string after n dot;
func tsa(v any, n int) s {
	if v != nil {
		str := reflect.TypeOf(v).String()
		tys := strings.Split(str, ".")
		if n < len(tys) {
			return sjoin(tys[n:], ".")
		} else {
			return ""
		}
	} else {
		return "nil"
	}
}

// value type string no first
func tps(v any) s {
	if v != nil {
		tstr := reflect.TypeOf(v).String()
		p := strings.Index(tstr, ".")
		if p == -1 {
			return tstr
		} else {
			return tstr[p+1:]
		}
	} else {
		return "nil"
	}
}

// type print
func tp(v any) {
	if v != nil {
		pq("type", reflect.TypeOf(v).String())
	} else {
		pq("type nil")
	}
}

// type print error
func tpe(v any) {
	if v != nil {
		pq("error type", reflect.TypeOf(v).String())
	} else {
		pq("error type nil")
	}
}

// app funcs
// app dir
func apdi() string {
	appdir, _ := filepath.Abs(filepath.Dir(os.Args[0]))
	appdir = strings.Replace(appdir, "\\", "/", -1)
	if appdir[len(appdir)-1] != '/' {
		appdir += "/"
	}
	return appdir
}

// panic type error
func et(v any) {
	if v != nil {
		E("type error", reflect.TypeOf(v).String())
	} else {
		pq("type error nil")
	}
}

// compare any
func cmp(a, b any) int {
	var s1, s2 s
	switch v := a.(type) {
	case s:
		s1 = v
	case z:
		s1 = s(v)
	case bool:
		s1 = Bas(v)
	case int8:
		s1 = dds(v)
	case int16:
		s1 = d2s(v)
	case int32:
		s1 = d4s(v)
	case int64:
		s1 = ds(v)
	case int:
		s1 = Is(v)
	case uint8:
		s1 = uus(v)
	case uint16:
		s1 = u2s(v)
	case uint32:
		s1 = u4s(v)
	case uint64:
		s1 = us(v)
	case uint:
		s1 = Us(v)
	case []string:
		s1 = sjoin(v, "\n")
	case []z:
		s1 = s(bytes.Join(v, z("\n")))
	default:
		et(a)
	}

	switch v := b.(type) {
	case s:
		s2 = v
	case z:
		s2 = s(v)
	case bool:
		s2 = Bas(v)
	case int8:
		s2 = dds(v)
	case int16:
		s2 = d2s(v)
	case int32:
		s2 = d4s(v)
	case int64:
		s2 = ds(v)
	case int:
		s2 = Is(v)
	case uint8:
		s2 = uus(v)
	case uint16:
		s2 = u2s(v)
	case uint32:
		s2 = u4s(v)
	case uint64:
		s2 = us(v)
	case uint:
		s2 = Us(v)
	case []string:
		s2 = sjoin(v, "\n")
	case []z:
		s2 = s(bytes.Join(v, z("\n")))
	default:
		et(a)
	}
	return strings.Compare(s1, s2)
}

func sleep(ns int64) {
	time.Sleep(time.Duration(ns))
}

// parenthesis
func paren(v s) s {
	if v != "" {
		return "(" + v + ")"
	} else {
		return ""
	}
}

// brack
func brack(v s) s {
	if v != "" {
		return "[" + v + "]"
	} else {
		return ""
	}
}

// brace
func brace(v s) s {
	if v != "" {
		return "{" + v + "}"
	} else {
		return ""
	}
}

type CodeChar = byte

// suport go code;
func code2lines(src []CodeChar) (ls [][]byte, er error) {
	p := 0
	pp := 0
	mustlfend := isSemicolonHeadSentence(src, p)
	for p < len(src) {
		var er error
		switch src[p] {
		case '{':
			p += 1
			p, er = until(src, p, "}")
		case '[':
			p += 1
			p, er = until(src, p, "]")
		case '(':
			p += 1
			p, er = until(src, p, ")")
		case '\'':
			p += 1
			p, er = until(src, p, "}")
		case '"':
			p += 1
			p, er = until(src, p, "'")
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			p += 1
			switch src[p] {
			case 'u':
				p += 5
			case 'h':
				p += 3
			case 't':
				p += 1
			case 'r':
				p += 1
			case 'n':
				p += 1
			case '"':
				p += 1
			case '\\':
				p += 1
			default:
				return nil, errors.New("unescape error at:" + Is(p))
			}
		case '\r', '\n':
			pq(p)
			ls = append(ls, src[pp:p])
			for src[p] == '\r' || src[p] == '\n' || src[p] == ' ' || src[p] == '\t' {
				p += 1
			}
			mustlfend = isSemicolonHeadSentence(src, p)
			pp = p
		case ';':
			if mustlfend == false {
				ls = append(ls, src[pp:p])
				p += 1
				mustlfend = isSemicolonHeadSentence(src, p)
				pp = p
			} else {
				p += 1
			}
		default:
			p += 1
		}
		pq(er, p, s(src[p:]))
		if er != nil {
			return nil, er
		}
	}
	if pp < len(src) {
		ls = append(ls, src[pp:])
	}
	return
}

func codeTrimSpace(code []CodeChar) (co []CodeChar) {
	var p int
	for p < len(code) {
		if code[p] == ' ' || code[p] == '\t' || code[p] == '\r' || code[p] == '\n' {
			p += 1
		} else {
			break
		}
	}
	var p1 = len(code) - 1
	for p1 >= 0 {
		if code[p1] == ' ' || code[p1] == '\t' || code[p1] == '\r' || code[p1] == '\n' {
			p1 -= 1
		} else {
			break
		}
	}
	return code[p : p1+1]
}

func isSemicolonHeadSentence(src []CodeChar, p int) (b bool) {
	i := bytes.IndexAny(src[p:], " \t\r\n")
	if i != -1 {
		v := s(src[p : p+i])
		switch v {
		case "if", "for":
			return true
		}
	}
	return false
}

func until(src []CodeChar, p int, et string) (np int, err error) {
	for p < len(src) {
		switch src[p] {
		case '{':
			p += 1
			if !(et == "\"") {
				p, err = until(src, p, "}")
			}
		case '[':
			p += 1
			if !(et == "\"") {
				p, err = until(src, p, "]")
			}
		case '(':
			p += 1
			if !(et == "\"") {
				p, err = until(src, p, ")")
			}
		case '\'':
			p += 1
			if !(et == "\"") {
				p, err = until(src, p, "'")
			}
		case '"':
			if et == "\"" {
				return p + 1, nil
			}
			p += 1
			np, err = until(src, p, "\"")
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			p += 1
			switch src[p] {
			case 'u':
				p += 5
			case 'h':
				p += 3
			case 't':
				p += 1
			case 'r':
				p += 1
			case 'n':
				p += 1
			case '"':
				p += 1
			case '\\':
				p += 1
			default:
				return p, errors.New("unescape error at:" + Is(p))
			}
		default:
			p += 1
		}
		if err != nil {
			return p, err
		}
		if bytes.HasPrefix(src[p:], z(et)) {
			return p + len(et), nil
		}
	}
	return np, err
}

func psz2(a []z) {
	for _, v := range a {
		pq(s(v))
	}
}

func codeFirstWord(src []CodeChar, p int) string {
	i := bytes.IndexAny(src[p:], " \t\r\n+-*/({[!@#$%^&*<>,./?:;'\"|\\`~")
	if i != -1 {
		return s(src[p : p+i])
	}
	return ""
}

func codeLineSplit(li []CodeChar) (phs [][]CodeChar) {
	re := regexp.MustCompile("([ \t]+|[a-z" + cnchars + "_][a-z0-9" + cnchars + "_]+|[\r\n]+|[0-9]+([.][0-9]+)?([e][0-9]+)?|[`][^`]*[`]|{|}|[\\[]|[\\]]|[(]|[)]|[\\+]|[-]|[*]|[/]|[%]|&|[|]|~|^|<<|>>|&~|[+]=|-=||[*]=|/=|%=|&=|[|]=|~=|<<=|>>=|&~=|&&|[|][|]|[+][+]|[-][-]|==|<|>|=|!||!=|<=|>=|:=|...|,|.|;|:|[?]|#)")
	ms := re.FindAllSubmatchIndex(li, -1)
	pr := 0
	for i := 0; i < len(ms); i += 1 {
		if pr != ms[i][0] {
			phs = append(phs, li[pr:ms[i][0]])
		}
		phs = append(phs, li[ms[i][0]:ms[i][1]])
		pr = ms[i][1]
	}
	if pr != len(li) {
		phs = append(phs, li[pr:])
	}
	return phs
}
