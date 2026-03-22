package main

/**
Trie（发音类似 "try"）或者说 前缀树 是一种树形数据结构，用于高效地存储和检索字符串数据集中的键。这一数据结构有相当多的应用情景，例如自动补全和拼写检查。

请你实现 Trie 类：

Trie() 初始化前缀树对象。
void insert(String word) 向前缀树中插入字符串 word 。
boolean search(String word) 如果字符串 word 在前缀树中，返回 true（即，在检索之前已经插入）；否则，返回 false 。
boolean startsWith(String prefix) 如果之前已经插入的字符串 word 的前缀之一为 prefix ，返回 true ；否则，返回 false 。

输入
["Trie", "insert", "search", "search", "startsWith", "insert", "search"]
[[], ["apple"], ["apple"], ["app"], ["app"], ["app"], ["app"]]
输出
[null, null, true, false, true, null, true]

解释
Trie trie = new Trie();
trie.insert("apple");
trie.search("apple");   // 返回 True
trie.search("app");     // 返回 False
trie.startsWith("app"); // 返回 True
trie.insert("app");
trie.search("app");     // 返回 True
*/

func main() {
	trie := &Trie{}
	trie.Insert("apple")
	//trie.Search("apple")   // 返回 True
	//trie.Search("app")     // 返回 False
	//trie.StartsWith("app") // 返回 True
	trie.Insert("app")
	trie.Search("app") // 返回 True
}

// Trie 表示的是字符的层数，例如：trie -> trie 说明有两个字符
type Trie struct {
	// 如果对应的children 数组不为空，说明这一层有这个字母
	children [26]*Trie
	isEnd    bool
}

func Constructor() Trie {
	return Trie{
		children: [26]*Trie{},
		isEnd:    false,
	}
}

func (this *Trie) Insert(word string) {
	cur := this
	for _, char := range word {
		if cur.children[char-'a'] == nil {
			tmp := &Trie{}
			cur.children[char-'a'] = tmp
			cur = tmp
		} else {
			cur = cur.children[char-'a']
		}
	}
	cur.isEnd = true
}

func (this *Trie) Search(word string) bool {
	cur := this
	for _, char := range word {
		if cur.children[char-'a'] == nil {
			return false
		}
		cur = cur.children[char-'a']
	}
	return cur.isEnd
}

func (this *Trie) StartsWith(prefix string) bool {
	cur := this
	for _, char := range prefix {
		if cur.children[char-'a'] == nil {
			return false
		}
		cur = cur.children[char-'a']
	}
	return true
}

/**
 * Your Trie object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Insert(word);
 * param_2 := obj.Search(word);
 * param_3 := obj.StartsWith(prefix);
 */
