import os

from django.conf import settings
from django.contrib.auth.views import redirect_to_login
from django.contrib.postgres.search import SearchHeadline, SearchQuery, SearchRank
from django.core.paginator import Paginator
from django.db.models import Count, F, OuterRef, Q, Subquery, Value
from django.db.models.functions import Coalesce, NullIf
from django.http import FileResponse, Http404, HttpResponseForbidden
from django.shortcuts import get_object_or_404, redirect, render
from django.urls import reverse
from django.utils.cache import patch_vary_headers

from .models import ForumCategory, Post, PostAttachment, SubForum, Topic
from .search import SNIPPET_START_SEL, SNIPPET_STOP_SEL

POSTS_PER_PAGE = 20


def _can_access(request, subforum):
    if not subforum.is_private:
        return True
    if not request.user.is_authenticated:
        return False
    if request.user.is_staff:
        return True
    if subforum.allowed_group_id is None:
        return False
    return request.user.groups.filter(pk=subforum.allowed_group_id).exists()


def _accessible_posts(request):
    qs = Post.objects.select_related("topic__subforum")
    if request.user.is_staff:
        return qs
    if not request.user.is_authenticated:
        return qs.filter(topic__subforum__is_private=False)
    group_ids = request.user.groups.values_list("id", flat=True)
    return qs.filter(
        Q(topic__subforum__is_private=False)
        | Q(topic__subforum__allowed_group__in=group_ids)
    )


def forum_search(request):
    q = request.GET.get("q", "")[:500].strip()
    is_htmx = request.headers.get("HX-Request") == "true"

    if not q:
        tmpl = "forum/search_results_partial.html" if is_htmx else "forum/search.html"
        response = render(request, tmpl, {"q": q})
        patch_vary_headers(response, ["HX-Request"])
        return response

    query = SearchQuery(q, config="russian", search_type="websearch")
    qs = (
        _accessible_posts(request)
        .select_related("topic", "topic__subforum", "author")
        .annotate(
            rank=SearchRank(F("search_vector"), query),
            snippet=SearchHeadline(
                "search_text",
                query,
                config="russian",
                start_sel=SNIPPET_START_SEL,
                stop_sel=SNIPPET_STOP_SEL,
            ),
        )
        .filter(search_vector=query)
        .order_by("-rank", F("created_at").desc(nulls_last=True), "id")
    )

    paginator = Paginator(qs, POSTS_PER_PAGE)
    page_obj = paginator.get_page(request.GET.get("page"))

    context = {"q": q, "page_obj": page_obj, "total_count": paginator.count}

    if not is_htmx:
        page_range = paginator.get_elided_page_range(
            page_obj.number, on_each_side=2, on_ends=2
        )
        context["elided_pages"] = [
            {"num": n, "is_ellipsis": n == Paginator.ELLIPSIS} for n in page_range
        ]

    template = "forum/search_results_partial.html" if is_htmx else "forum/search.html"
    response = render(request, template, context)
    patch_vary_headers(response, ["HX-Request"])
    return response


def forum_index(request):
    categories = list(ForumCategory.objects.prefetch_related("subforums").all())
    for cat in categories:
        by_parent = {}
        for sf in cat.subforums.all():
            by_parent.setdefault(sf.phpbb_parent_id, []).append(sf)
        cat.direct_subforums = by_parent.get(cat.id, [])
        for sf in cat.direct_subforums:
            sf.children = by_parent.get(sf.id, [])
    if request.user.is_authenticated:
        user_group_ids = set(request.user.groups.values_list("id", flat=True))
    else:
        user_group_ids = set()
    return render(
        request,
        "forum/forum.html",
        {
            "categories": categories,
            "user_group_ids": user_group_ids,
            "user_is_staff": request.user.is_staff,
        },
    )


def _display_name(qs):
    return qs.annotate(
        _name=Coalesce(NullIf("author_username", Value("")), "author__username")
    ).values("_name")


def subforum_topics(request, pk):
    subforum = get_object_or_404(SubForum, pk=pk)
    if not _can_access(request, subforum):
        if not request.user.is_authenticated:
            return redirect_to_login(request.get_full_path())
        return HttpResponseForbidden()
    first_post = Post.objects.filter(topic=OuterRef("pk")).order_by("created_at")
    last_post = Post.objects.filter(topic=OuterRef("pk")).order_by("-created_at")
    topics_qs = subforum.topics.annotate(
        first_author=Subquery(_display_name(first_post)[:1]),
        last_post_author=Subquery(_display_name(last_post)[:1]),
        last_post_at=Subquery(last_post.values("created_at")[:1]),
    ).order_by(F("last_post_at").desc(nulls_last=True))
    paginator = Paginator(topics_qs, 25)
    page_obj = paginator.get_page(request.GET.get("page"))
    is_htmx = request.headers.get("HX-Request") == "true"
    template = (
        "forum/subforum_topics_partial.html" if is_htmx else "forum/subforum.html"
    )
    context = {"subforum": subforum, "page_obj": page_obj}
    if not is_htmx:
        page_range = paginator.get_elided_page_range(
            page_obj.number, on_each_side=2, on_ends=2
        )
        context["elided_pages"] = [
            {"num": n, "is_ellipsis": n == Paginator.ELLIPSIS} for n in page_range
        ]
    response = render(request, template, context)
    patch_vary_headers(response, ["HX-Request"])
    return response


def topic_posts(request, pk, *, demo=False):
    topic = get_object_or_404(Topic.objects.select_related("subforum"), pk=pk)
    if not _can_access(request, topic.subforum):
        if not request.user.is_authenticated:
            return redirect_to_login(request.get_full_path())
        return HttpResponseForbidden()
    posts_qs = topic.posts.select_related("author").order_by("created_at", "id")
    paginator = Paginator(posts_qs[1:] if demo else posts_qs, POSTS_PER_PAGE)
    page_obj = paginator.get_page(request.GET.get("page"))
    is_htmx = request.headers.get("HX-Request") == "true"
    if demo:
        is_htmx = False
        template = "demo/club_topic.html"
    else:
        template = "forum/topic_posts_partial.html" if is_htmx else "forum/topic.html"
    context = {"topic": topic, "page_obj": page_obj}
    if demo:
        context["publication"] = posts_qs.first()
        context["contributors"] = (
            _display_name(posts_qs)
            .annotate(name=F("_name"), total=Count("pk"))
            .order_by("-total", "name")
        )
        context["last_post"] = posts_qs.last()
    if not is_htmx:
        page_range = paginator.get_elided_page_range(
            page_obj.number, on_each_side=2, on_ends=2
        )
        context["elided_pages"] = [
            {"num": n, "is_ellipsis": n == Paginator.ELLIPSIS} for n in page_range
        ]
    response = render(request, template, context)
    patch_vary_headers(response, ["HX-Request"])
    return response


def viewtopic_redirect(request):
    p = request.GET.get("p")
    t = request.GET.get("t")
    f_id = request.GET.get("f")

    if p:
        try:
            post = Post.objects.select_related("topic__subforum").get(phpbb_id=int(p))
        except Post.DoesNotExist, ValueError, TypeError:
            raise Http404
        if not _can_access(request, post.topic.subforum):
            if not request.user.is_authenticated:
                return redirect_to_login(request.get_full_path())
            return HttpResponseForbidden()
        if post.created_at is None:
            posts_before = (
                Post.objects.filter(
                    topic=post.topic,
                )
                .filter(
                    Q(created_at__isnull=False)
                    | Q(created_at__isnull=True, id__lt=post.id)
                )
                .count()
            )
        else:
            posts_before = (
                Post.objects.filter(
                    topic=post.topic,
                )
                .filter(
                    Q(created_at__lt=post.created_at)
                    | Q(created_at=post.created_at, id__lt=post.id)
                )
                .count()
            )
        page = posts_before // POSTS_PER_PAGE + 1
        url = reverse("topic-posts", args=[post.topic.pk])
        if page > 1:
            url += f"?page={page}"
        return redirect(f"{url}#post-{post.pk}", permanent=True)

    if t:
        try:
            topic = Topic.objects.select_related("subforum").get(phpbb_id=int(t))
        except Topic.DoesNotExist, ValueError, TypeError:
            raise Http404
        if not _can_access(request, topic.subforum):
            if not request.user.is_authenticated:
                return redirect_to_login(request.get_full_path())
            return HttpResponseForbidden()
        start = request.GET.get("start")
        page = 1
        if start:
            try:
                page = max(1, int(start) // POSTS_PER_PAGE + 1)
            except ValueError, TypeError:
                pass
        url = reverse("topic-posts", args=[topic.pk])
        if page > 1:
            url += f"?page={page}"
        return redirect(url, permanent=True)

    if f_id:
        try:
            subforum = SubForum.objects.get(phpbb_id=int(f_id))
        except SubForum.DoesNotExist, ValueError, TypeError:
            raise Http404
        if not _can_access(request, subforum):
            if not request.user.is_authenticated:
                return redirect_to_login(request.get_full_path())
            return HttpResponseForbidden()
        return redirect(reverse("subforum-topics", args=[subforum.pk]), permanent=True)

    return redirect(reverse("forum-index"), permanent=True)


def serve_attachment(request, pk):
    att = get_object_or_404(
        PostAttachment.objects.select_related("post__topic__subforum"), pk=pk
    )
    if not _can_access(request, att.post.topic.subforum):
        if not request.user.is_authenticated:
            return redirect_to_login(request.get_full_path())
        return HttpResponseForbidden()
    path = (
        settings.MEDIA_ROOT
        / "forum"
        / "attachments"
        / os.path.basename(att.physical_filename)
    )
    if not path.is_file():
        raise Http404
    SAFE_INLINE_TYPES = {"image/jpeg", "image/png", "image/gif", "image/webp"}
    serve_inline = att.mimetype in SAFE_INLINE_TYPES
    return FileResponse(
        open(path, "rb"),
        as_attachment=not serve_inline,
        filename=att.real_filename,
        content_type=att.mimetype or "application/octet-stream",
    )
