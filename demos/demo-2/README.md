# pre-check
db.prompts.estimatedDocumentCount()

# 1-no-index

```
db.prompts.find({act: 'Film Critic', model: 'gemini-1.5-pro'}, {_id: 0, act: 1, model: 1, prompt_text: 1}).sort({likes: -1}).explain('executionStats')
```

# 1.1-just-equality-index

```
db.prompts.createIndex({act: 1, model: 1}, {background: true, name: 'act_1_model_1'})
```

```
 db.prompts.totalIndexSize()
```

```
db.prompts.find({act: 'Film Critic', model: 'gemini-1.5-pro'}, {_id: 0, act: 1, model: 1, prompt_text: 1}).sort({likes: -1}).explain('executionStats')
```


# 1.2-with-es-index

```
db.prompts.createIndex({act: 1, model: 1, likes: -1}, {background: true, name: 'act_1_model_1_likes_-1'})
```

```
 db.prompts.totalIndexSize()
```

```
db.prompts.find({act: 'Film Critic', model: 'gemini-1.5-pro'}, {_id: 0, act: 1, model: 1, prompt_text: 1}).sort({likes: -1}).explain('executionStats')
```

# 2-covered-query

```
db.prompts.createIndex({act: 1, model: 1, likes: -1, prompt_text: 1}, {background: true, name: 'act_1_model_1_likes_-1_prompt_text_1'})
```

```
 db.prompts.totalIndexSize()
```

```
db.prompts.find({act: 'Film Critic', model: 'gemini-1.5-pro'}, {_id: 0, act: 1, model: 1, likes: 1, prompt_text: 1 }).sort({likes: -1}).explain('executionStats')
```