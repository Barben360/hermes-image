import unittest
from types import SimpleNamespace
from unittest import mock

from helpers import FakeLlm, art, arts
from tech_radar import ChatLlm, LlmError, Summary, rank, summarize


class RankTest(unittest.TestCase):
    def test_rank_orders_by_score_and_caps(self):
        llm = FakeLlm([{"selected": [{"id": i, "score": i % 7} for i in range(14)]}])
        got = rank(llm, "interests", arts(14))
        self.assertEqual(len(got), 10)
        self.assertEqual(got[0].title, "t6")
        scores = [int(a.title[1:]) % 7 for a in got]
        self.assertEqual(scores, sorted(scores, reverse=True))

    def test_rank_tolerates_messy_ids(self):
        llm = FakeLlm([{"selected": [{"id": "1", "score": 9}, {"id": 1, "score": 8}, {"id": 99, "score": 10}, {"id": "x"}]}])
        self.assertEqual([a.title for a in rank(llm, "i", arts(3))], ["t1"])

    def test_rank_retries_once(self):
        llm = FakeLlm([LlmError("answer is not JSON"), {"selected": [{"id": 2, "score": 9}]}])
        self.assertEqual([a.title for a in rank(llm, "i", arts(3))], ["t2"])
        self.assertEqual(len(llm.calls), 2)

    def test_rank_gives_up_after_one_retry(self):
        llm = FakeLlm([LlmError("a"), {"selected": []}, {"selected": [{"id": 0, "score": 1}]}])
        with self.assertRaises(LlmError):
            rank(llm, "i", arts(3))
        self.assertEqual(len(llm.calls), 2)

    def test_rank_nothing_valid_raises(self):
        with self.assertRaises(LlmError):
            rank(FakeLlm([{"selected": []}, {"selected": []}]), "i", arts(3))
        with self.assertRaises(LlmError):
            rank(FakeLlm([{"other": 1}, {"selected": [{"id": 99}]}]), "i", arts(3))

    def test_rank_prompt_holds_interests_and_cut_descriptions(self):
        llm = FakeLlm([{"selected": [{"id": 0, "score": 5}]}])
        rank(llm, "Docker", [art("t0", description="x" * 1000)])
        self.assertIn("Docker", llm.calls[0][1])
        self.assertIn("x" * 400, llm.calls[0][1])
        self.assertNotIn("x" * 401, llm.calls[0][1])


class SummarizeTest(unittest.TestCase):
    def test_summarize_valid_answer(self):
        llm = FakeLlm([{"emoji": "🐳", "keywords": ["Docker", "Compose"], "summary": "S."}])
        self.assertEqual(summarize(llm, "i", art("t"), "b"), Summary("🐳", ["Docker", "Compose"], "S."))
        self.assertIn("b", llm.calls[0][1])

    def test_summarize_trims_keywords_to_five(self):
        llm = FakeLlm([{"emoji": "🐳", "keywords": ["a", "b", "c", "d", "e", "f"], "summary": "S."}])
        self.assertEqual(summarize(llm, "i", art("t"), "b").keywords, ["a", "b", "c", "d", "e"])

    def test_summarize_retries_once_then_falls_back(self):
        llm = FakeLlm([LlmError("bad"), {"emoji": "", "keywords": [], "summary": ""}])
        s = summarize(llm, "i", art("t", description="desc"), "body")
        self.assertEqual((s.emoji, s.keywords, s.summary), ("📰", [], "desc"))
        self.assertEqual(len(llm.calls), 2)

    def test_summarize_retry_can_succeed(self):
        llm = FakeLlm([{"emoji": "🐳"}, {"emoji": "🐳", "keywords": ["K"], "summary": "Second try."}])
        self.assertEqual(summarize(llm, "i", art("t"), "b").summary, "Second try.")

    def test_summarize_fallback_without_description(self):
        llm = FakeLlm([LlmError("a"), LlmError("b")])
        self.assertEqual(summarize(llm, "i", art("t"), "").summary, "Content unavailable.")


def answer(content):
    return [mock.Mock(message=mock.Mock(content=content))]


THINKING = {"type": "thinking", "thinking": [{"type": "text", "text": '{"ok": "thought"}'}]}


class ChatLlmTest(unittest.TestCase):
    def ask(self, content):
        with mock.patch("openai.OpenAI") as client_cls:
            create = client_cls.return_value.chat.completions.create
            create.return_value.choices = answer(content)
            return ChatLlm("k", "https://api.mistral.ai/v1", "mistral-5-nano").complete_json("s", "u"), create, client_cls

    def test_error_hides_key(self):
        with mock.patch("openai.OpenAI") as client_cls:
            client_cls.return_value.chat.completions.create.side_effect = Exception("bad key sk-secret123")
            llm = ChatLlm("sk-secret123", "https://api.mistral.ai/v1", "mistral-5-nano")
            with self.assertRaises(LlmError) as cm:
                llm.complete_json("s", "u")
        self.assertNotIn("sk-secret123", str(cm.exception))
        self.assertIn("***", str(cm.exception))

    def test_sends_json_mode_and_model_without_temperature(self):
        data, create, client_cls = self.ask('{"ok": 1}')
        self.assertEqual(data, {"ok": 1})
        kwargs = create.call_args.kwargs
        self.assertEqual(kwargs["model"], "mistral-5-nano")
        self.assertEqual(kwargs["response_format"], {"type": "json_object"})
        self.assertNotIn("temperature", kwargs)  # Mistral 5 answers 400 to one
        client_cls.assert_called_once_with(api_key="k", base_url="https://api.mistral.ai/v1", timeout=120, max_retries=2)

    def test_answer_in_blocks_skips_the_thinking(self):
        self.assertEqual(self.ask([THINKING, {"type": "text", "text": '{"ok": '}, {"type": "text", "text": "1}"}])[0], {"ok": 1})

    def test_answer_in_sdk_objects(self):
        blocks = [SimpleNamespace(**THINKING), SimpleNamespace(type="text", text='{"ok": 1}')]
        self.assertEqual(self.ask(blocks)[0], {"ok": 1})

    def test_unusable_answers_are_llm_errors(self):
        for content in ("nope", "[1]", "", None, [], [THINKING], [{"type": "text", "text": None}]):
            with self.subTest(content=content), self.assertRaises(LlmError):
                self.ask(content)


if __name__ == "__main__":
    unittest.main()
