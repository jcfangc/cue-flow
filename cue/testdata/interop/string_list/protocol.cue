package string_list

import flow "github.com/jcfangc/cue-flow:cueflow"

#Query: {
	id:    string & !=""
	tags: [...(string & !="" & =~"^[a-z]+$")]
}

#Result: {
	id:    string & !=""
	tags: [...(string & !="" & =~"^[a-z]+$")]
}

protocol: flow.#Protocol & {
	messages: {Query: #Query, Result: #Result}
	initial:  "Ready"
	states: {
		Ready:      {recv: {Query: "Responding"}}
		Responding: {send: {Result: "Ready"}}
	}
}
